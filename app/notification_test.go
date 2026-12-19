package main

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"menubar-executor/internal/config"
	"menubar-executor/internal/runner"
)

// 通知 ID 里带着目标信息：执行通知带历史记录 ID。
// 之前 history: 分支只按前缀打开历史分区，记录 ID 被丢掉，点通知落在空白详情上。
func TestHistoryIDFromNotification(t *testing.T) {
	cases := []struct {
		id        string
		want      string
		wantMatch bool
	}{
		{"history:0E1F2A3B-4C5D-6E7F-8091-A2B3C4D5E6F7", "0E1F2A3B-4C5D-6E7F-8091-A2B3C4D5E6F7", true},
		{"history:", "", true},
		{"other:1", "", false},
		{"", "", false},
	}
	for _, c := range cases {
		got, ok := historyIDFromNotification(c.id)
		if ok != c.wantMatch || got != c.want {
			t.Errorf("historyIDFromNotification(%q) = (%q, %v), want (%q, %v)",
				c.id, got, ok, c.want, c.wantMatch)
		}
	}
}

// 点执行通知要直接定位到那条记录，否则用户还得自己在列表里找。
func TestSelectHistoryRecord(t *testing.T) {
	su := &settingsUI{histSel: ui.NewSignal("")}
	su.selectHistoryRecord("abc")
	if got := su.histSel.Peek(); got != "abc" {
		t.Errorf("histSel = %q, want abc", got)
	}
	// 空 ID 不改变当前选中（通知里没有记录时不要清掉用户的选中）。
	su.selectHistoryRecord("")
	if got := su.histSel.Peek(); got != "abc" {
		t.Errorf("空 ID 不该清选中，histSel = %q", got)
	}
}

func TestBuildNotification(t *testing.T) {
	cmd := &config.Command{ID: "C1", Name: "部署"}

	ok := buildNotification(cmd, runner.Outcome{Success: true, Output: "  done\n"}, "REC1")
	if ok.Title != appName || ok.Subtitle != "命令: 部署" || ok.ID != "history:REC1" || ok.Body != "输出: done" {
		t.Fatalf("success notification = %+v", ok)
	}

	empty := buildNotification(cmd, runner.Outcome{Success: true, Output: "  "}, "REC2")
	if empty.Body != "" {
		t.Fatalf("empty success body = %q, want empty", empty.Body)
	}

	failCode := buildNotification(cmd, runner.Outcome{Success: false, ExitCode: 2, Output: "err detail"}, "REC3")
	if failCode.Body != "错误: 退出码 2\n输出: err detail" {
		t.Fatalf("failCode body = %q", failCode.Body)
	}

	// Failure 与 Output 相同时不重复拼两遍。
	failDup := buildNotification(cmd, runner.Outcome{Success: false, Failure: "boom", Output: "boom\n"}, "REC4")
	if failDup.Body != "错误: boom" {
		t.Fatalf("failDup body = %q", failDup.Body)
	}

	long := strings.Repeat("x", 150)
	trunc := buildNotification(cmd, runner.Outcome{Success: true, Output: long}, "REC5")
	if got := len([]rune(strings.TrimPrefix(trunc.Body, "输出: "))); got != 100 {
		t.Fatalf("truncated runes = %d, want 100", got)
	}
}

func TestRunnerCommandFor(t *testing.T) {
	dir := "  /tmp/work  "
	req := runnerCommandFor(&config.Command{
		Command:          "echo hi",
		WorkingDirectory: &dir,
		DirectExecution:  true,
	})
	if req.Command != "echo hi" || req.WorkingDirectory != "/tmp/work" || !req.DirectExecution {
		t.Fatalf("runnerCommandFor = %+v", req)
	}
	if req.Timeout != runner.DefaultTimeout || req.MaxOutputBytes != runner.DefaultMaxOutputBytes {
		t.Fatalf("defaults mismatch: %+v", req)
	}
}
