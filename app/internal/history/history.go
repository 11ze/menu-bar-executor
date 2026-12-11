package history

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// Record 与 Swift ExecutionRecord 的 JSON 字段一一对应。
type Record struct {
	ID          string `json:"id"`
	CommandName string `json:"commandName"`
	CommandText string `json:"commandText"`
	ExecutedAt  string `json:"executedAt"`
	Success     bool   `json:"success"`
	Output      string `json:"output,omitempty"`
	// Failure 记录超时/启动失败的原因（旧版是塞进 output 的 localizedDescription）。
	// Output 为空时详情页靠它说明为什么失败；旧记录没有这个字段，读回为空串。
	Failure string `json:"failure,omitempty"`
	// 执行时的工作目录与「直接执行」标记：旧版记录里没有这两项，
	// 缺失时按空目录/走 shell 处理，行为与旧版一致。
	WorkingDirectory string `json:"workingDirectory,omitempty"`
	DirectExecution  bool   `json:"directExecution,omitempty"`
}

// MaxRecords 与旧版一致：最多保留 100 条，新的在前。
const MaxRecords = 100

// maxOutputRunes 与旧版 output?.truncated(to: 500) 一致。
const maxOutputRunes = 500

// Store 读写 history.json，失败时静默（旧版行为）。
type Store struct {
	mu      sync.Mutex
	path    string
	records []Record
	loaded  bool
}

// Open 读取 history.json；文件缺失视为空历史，解析失败时 loaded=false，
// 避免后续 Add 静默覆盖损坏文件（与旧版 isLoaded 语义一致）。
func Open(path string) *Store {
	s := &Store{path: path}
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		s.loaded = true
		return s
	}
	if err != nil {
		return s
	}
	var records []Record
	if err := json.Unmarshal(raw, &records); err != nil {
		return s
	}
	if len(records) > MaxRecords {
		records = records[:MaxRecords]
	}
	s.records = records
	s.loaded = true
	return s
}

// Add 插入一条记录并写盘，返回落账的记录。
// 调用方填好命令信息（含执行时的工作目录与直接执行标记，用于「重新执行」原样重跑），
// ID、执行时间与输出截断由这里补全。
func (s *Store) Add(rec Record) Record {
	s.mu.Lock()
	defer s.mu.Unlock()
	id, err := NewUUID()
	if err != nil {
		return Record{}
	}
	rec.ID = strings.ToUpper(id)
	rec.ExecutedAt = FormatISO8601(time.Now())
	rec.Output = truncate(rec.Output, maxOutputRunes)
	rec.Failure = truncate(rec.Failure, maxOutputRunes)
	s.records = append([]Record{rec}, s.records...)
	if len(s.records) > MaxRecords {
		s.records = s.records[:MaxRecords]
	}
	s.save()
	return rec
}

// Records 返回副本，新的在前。
func (s *Store) Records() []Record {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Record(nil), s.records...)
}

// Clear 清空历史；与旧版一致，损坏文件不阻止主动清空。
func (s *Store) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	// 必须写 []，旧版按 [ExecutionRecord] 解码 null 会失败。
	s.records = []Record{}
	s.loaded = true
	s.save()
}

func (s *Store) save() {
	if !s.loaded {
		return
	}
	data, err := json.MarshalIndent(s.records, "", "  ")
	if err != nil {
		return
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return
	}
	_ = os.Rename(tmp, s.path)
}

func truncate(s string, limit int) string {
	if utf8.RuneCountInString(s) <= limit {
		return s
	}
	runes := []rune(s)
	return string(runes[:limit])
}

// FormatISO8601 输出不带小数秒的 UTC 时间，Swift JSONDecoder.iso8601 才能读回。
func FormatISO8601(t time.Time) string {
	return t.UTC().Format("2006-01-02T15:04:05Z")
}

// NewUUID 生成大写 UUIDv4，与 Swift UUID.uuidString 一致。
func NewUUID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%X-%X-%X-%X-%X", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}
