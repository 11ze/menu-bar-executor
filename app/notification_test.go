package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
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
