package main

import (
	"testing"
	"time"
)

// isoAt 按本地时区构造时间再转成历史记录的 ISO8601 UTC 串。
func isoAt(y int, mo time.Month, d, h, mi, s int) string {
	return time.Date(y, mo, d, h, mi, s, 0, time.Local).UTC().Format(time.RFC3339)
}

// 执行历史的时间列用紧凑中文格式，与被删的 Swift 实现一致：
// 今天/昨天显示到秒，同年显示月日时分，跨年补年份。
func TestFormatExecutedAtChinese(t *testing.T) {
	now := time.Date(2026, 3, 8, 15, 30, 0, 0, time.Local)
	cases := []struct {
		name string
		at   string
		want string
	}{
		{"今天到秒", isoAt(2026, 3, 8, 9, 5, 3), "今天 09:05:03"},
		{"昨天到秒", isoAt(2026, 3, 7, 23, 59, 59), "昨天 23:59:59"},
		{"同年月日时分", isoAt(2026, 1, 2, 8, 7, 0), "1月2日 08:07"},
		{"跨年补年份", isoAt(2025, 12, 31, 23, 0, 0), "2025年12月31日 23:00"},
	}
	for _, c := range cases {
		if got := formatExecutedAtAt(c.at, now); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

// 时间串损坏时原样返回，不能显示空白或 panic（旧记录可能被手改）。
func TestFormatExecutedAtKeepsUnparsable(t *testing.T) {
	if got := formatExecutedAt("not-a-time"); got != "not-a-time" {
		t.Errorf("无法解析时应原样返回, got %q", got)
	}
}
