package history

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func TestReadOldSchema(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "history.json")
	raw := `[
	  {"id":"AAAA0000-0000-4000-8000-000000000001","commandName":"Git 状态","commandText":"git status","executedAt":"2026-12-10T09:00:00Z","success":true,"output":"clean"},
	  {"id":"AAAA0000-0000-4000-8000-000000000002","commandName":"失败","commandText":"false","executedAt":"2026-12-10T08:00:00Z","success":false}
	]`
	if err := os.WriteFile(path, []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	s := Open(path)
	records := s.Records()
	if len(records) != 2 || records[0].CommandName != "Git 状态" || records[1].Output != "" || records[1].Success {
		t.Fatalf("%+v", records)
	}
}

func TestAddOrderCapAndTruncate(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "history.json")
	s := Open(path)
	long := strings.Repeat("汉", 900)
	for i := 0; i < MaxRecords+5; i++ {
		s.Add(Record{CommandName: "命令", CommandText: "true", Success: true, Output: long})
	}
	records := s.Records()
	if len(records) != MaxRecords {
		t.Fatalf("cap %d", len(records))
	}
	if got := len([]rune(records[0].Output)); got != maxOutputRunes {
		t.Fatalf("truncate %d", got)
	}
	if !IsUUID(records[0].ID) || records[0].ID != strings.ToUpper(records[0].ID) {
		t.Fatalf("id %q", records[0].ID)
	}
	time.Sleep(2 * time.Millisecond)
	s.Add(Record{CommandName: "第二条", CommandText: "pwd"})
	records = s.Records()
	if records[0].CommandName != "第二条" || records[1].CommandName != "命令" {
		t.Fatal("newest first")
	}
	reopened := Open(path)
	if len(reopened.Records()) != MaxRecords || reopened.Records()[0].CommandName != "第二条" {
		t.Fatalf("persisted %+v", reopened.Records()[0])
	}
}

func TestCorruptFileNotOverwritten(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "history.json")
	broken := `[{"id":`
	if err := os.WriteFile(path, []byte(broken), 0o644); err != nil {
		t.Fatal(err)
	}
	s := Open(path)
	if got := s.Records(); len(got) != 0 {
		t.Fatalf("%+v", got)
	}
	s.Add(Record{CommandName: "新记录", CommandText: "true", Success: true, Output: "x"})
	raw, _ := os.ReadFile(path)
	if string(raw) != broken {
		t.Fatalf("corrupt file was overwritten: %s", raw)
	}
	s.Clear()
	raw, _ = os.ReadFile(path)
	if strings.TrimSpace(string(raw)) != "null" && strings.TrimSpace(string(raw)) != "[]" {
		t.Fatalf("clear should persist empty list: %s", raw)
	}
}

func TestISO8601NoFraction(t *testing.T) {
	got := FormatISO8601(time.Date(2026, 12, 11, 5, 4, 3, 999_000_000, time.UTC))
	if got != "2026-12-11T05:04:03Z" {
		t.Fatalf("%q", got)
	}
}

func TestOutputOmittedWhenEmpty(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "history.json")
	Open(path).Add(Record{CommandName: "x", CommandText: "true", Success: true})
	raw, _ := os.ReadFile(path)
	var generic []map[string]any
	if err := json.Unmarshal(raw, &generic); err != nil {
		t.Fatal(err)
	}
	if _, ok := generic[0]["output"]; ok {
		t.Fatalf("empty output must be omitted: %s", raw)
	}
}

func IsUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, r := range s {
		switch i {
		case 8, 13, 18, 23:
			if r != '-' {
				return false
			}
		default:
			if !strings.ContainsRune("0123456789ABCDEFabcdef", r) {
				return false
			}
		}
	}
	return true
}

// TestClearWritesEmptyArray 校验清空后落盘是 [] 而不是 null：旧版解码 null 会失败。
func TestClearWritesEmptyArray(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "history.json")
	s := Open(path)
	s.Add(Record{CommandName: "a", CommandText: "echo a", Success: true, Output: "a\n"})
	s.Clear()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(raw)) != "[]" {
		t.Fatalf("cleared file = %q, want []", strings.TrimSpace(string(raw)))
	}
}

// TestRecordKeepsReplayFields 校验执行时的目录与「直接执行」标记能落盘并读回：
// 「重新执行」要靠这两项原样重跑，缺失时只能退化成 shell + 空目录。
func TestRecordKeepsReplayFields(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "history.json")
	Open(path).Add(Record{
		CommandName:      "构建",
		CommandText:      "mygo build",
		Success:          true,
		WorkingDirectory: "/tmp/x",
		DirectExecution:  true,
	})
	rec := Open(path).Records()[0]
	if rec.WorkingDirectory != "/tmp/x" || !rec.DirectExecution {
		t.Fatalf("replay fields lost: %+v", rec)
	}
	// 旧版记录没有这两项，读回时为空/false，行为与旧版一致。
	s := Open(path)
	s.Add(Record{CommandName: "旧", CommandText: "true", Success: true})
	if r := s.Records()[0]; r.WorkingDirectory != "" || r.DirectExecution {
		t.Fatalf("legacy record: %+v", r)
	}
}

// 失败的历史必须留下原因：超时/启动失败时 Output 是空的，
// 详情页只显示「失败 + （无输出）」，用户看不出为什么失败。
func TestRecordKeepsFailure(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.json")
	Open(path).Add(Record{CommandName: "慢", CommandText: "sleep 60", Success: false, Failure: "已超时（30s）"})
	rec := Open(path).Records()[0]
	if rec.Failure != "已超时（30s）" {
		t.Fatalf("failure lost: %+v", rec)
	}

	// 失败原因同样按 500 字截断，别让一条记录撑大文件。
	long := strings.Repeat("x", maxOutputRunes+100)
	Open(path).Add(Record{CommandName: "长", CommandText: "false", Success: false, Failure: long})
	if got := utf8.RuneCountInString(Open(path).Records()[0].Failure); got != maxOutputRunes {
		t.Errorf("failure runes = %d, want %d", got, maxOutputRunes)
	}

	// 旧记录没有这个字段，读回是空串。
	Open(path).Add(Record{CommandName: "旧", CommandText: "true", Success: true})
	if got := Open(path).Records()[0].Failure; got != "" {
		t.Errorf("legacy record failure = %q, want 空", got)
	}
}
