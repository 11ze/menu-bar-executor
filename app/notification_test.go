package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// 通知 ID 里带着目标信息：更新通知带下载页 URL，执行通知带历史记录 ID。
// 之前 history: 分支只按前缀打开历史分区，记录 ID 被丢掉，点通知落在空白详情上。
func TestNotificationTarget(t *testing.T) {
	cases := []struct {
		id        string
		kind      string
		value     string
		wantMatch bool
	}{
		{"history:0E1F2A3B-4C5D-6E7F-8091-A2B3C4D5E6F7", "history", "0E1F2A3B-4C5D-6E7F-8091-A2B3C4D5E6F7", true},
		{"update:https://github.com/11ze/menu-bar-executor/releases", "update", "https://github.com/11ze/menu-bar-executor/releases", true},
		{"history:", "history", "", true},
		{"other:1", "", "", false},
		{"", "", "", false},
	}
	for _, c := range cases {
		kind, value, ok := notificationTarget(c.id)
		if ok != c.wantMatch || kind != c.kind || value != c.value {
			t.Errorf("notificationTarget(%q) = (%q, %q, %v), want (%q, %q, %v)",
				c.id, kind, value, ok, c.kind, c.value, c.wantMatch)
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
