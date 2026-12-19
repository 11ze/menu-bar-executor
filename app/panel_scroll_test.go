package main

import (
	"fmt"
	"maps"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"menubar-executor/internal/config"
	"menubar-executor/internal/palette"
	"menubar-executor/internal/runner"
)

// panelScrollApp 造两组的命令：Git 组有 n 条，Work 组只有一条 zebra。
// n 条超过最小高度能装下的数量，列表就必须滚动才看得全；而单字母 z 只匹配
// Work 组那一条，所以过滤后的列表顶部是 Work 组头，清空后它在完整列表里
// 已经不是第一行了。
func panelScrollApp(t *testing.T, n int) *app {
	t.Helper()
	a := newTestApp(t)
	git, work := "Git", "Work"
	cmds := make([]config.Command, 0, n+1)
	for i := range n {
		cmds = append(cmds, config.Command{
			ID:      fmt.Sprintf("C%d", i),
			Name:    fmt.Sprintf("item%02d", i),
			Command: "true",
			Group:   &git,
		})
	}
	cmds = append(cmds, config.Command{ID: "Z", Name: "zebra", Command: "true", Group: &work})
	seedTestSettings(a, config.Settings{Commands: cmds, GroupOrder: []string{git, work}})
	a.query = ui.NewSignal("")
	a.model = ui.NewSignalFunc(palette.Model{}, modelEqual)
	a.sel = ui.NewSignal("")
	a.auto = ui.NewSignalFunc(map[string]autoState{}, maps.Equal)
	a.handles = map[string]*runner.Handle{}
	a.rebuild()
	return a
}

// 清空搜索后应该又看到第一条命令。列表在结果从「只剩一条」变回「全部」
// 时会按原来顶部那一项保持位置，用户就停在了某一组的组头上，看不到开头。
func TestClearSearchShowsListFromTop(t *testing.T) {
	a := panelScrollApp(t, 12)
	tt := ui.NewTester(a.view, panelWidth, minHeight)
	defer tt.Close()
	tt.Frame()

	first := "item00"
	before, ok := tt.Find(first)
	if !ok {
		t.Fatalf("开场找不到第一行 %q", first)
	}
	if before.Y > minHeight {
		t.Fatalf("开场第一行就跑到可视区外：%+v", before)
	}

	// 真实输入是逐字敲、逐字退格的：清空会先经过「只剩 z、匹配 Work 组那
	// 一条」的非空中间态，列表就是在那一步把顶部锚到了 Work 组头。
	for _, q := range []string{"zzz", "zz", "z", ""} {
		a.query.Set(q)
		tt.Frame()
	}

	after, ok := tt.Find(first)
	if !ok {
		t.Fatalf("清空搜索后找不到第一行 %q", first)
	}
	if after.Y != before.Y {
		t.Fatalf("清空搜索后第一行从 y=%v 移动到了 %v，列表没有回到顶部", before.Y, after.Y)
	}
}

// 查询没变的重建不该动用户的滚动位置：面板开着时外部改了 settings.json，
// reloadFromDisk 会走 rebuild，列表若被弹回顶部，用户正在找的那一行就丢了。
func TestRebuildWithoutQueryChangeKeepsScroll(t *testing.T) {
	a := panelScrollApp(t, 20)
	tt := ui.NewTester(a.view, panelWidth, minHeight)
	defer tt.Close()
	tt.Frame()

	a.list.ScrollTo(8, 0)
	tt.Advance(2 * time.Second)
	tt.Frame()
	if r, ok := tt.Find("item00"); ok && r.Y >= 0 {
		t.Fatalf("列表没滚走第一行，测试前提不成立：%+v", r)
	}

	a.rebuild()
	tt.Advance(2 * time.Second)
	tt.Frame()
	if r, ok := tt.Find("item00"); ok && r.Y >= 0 {
		t.Fatalf("查询没变，重建却把列表弹回了顶部：item00 在 %+v", r)
	}
}
