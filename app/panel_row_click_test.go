package main

import (
	"maps"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"menubar-executor/internal/config"
	"menubar-executor/internal/history"
	"menubar-executor/internal/palette"
	"menubar-executor/internal/runner"
)

// 面板的行是 36 点高、带内边距的一整条，名字文字只占中间约 15 点。
// 点击只要落在行内就该执行：挂在名字那一层时，点在行内边距上只会选中行、
// 什么都不执行，用户看到的就是「点了一条命令没反应」。
func TestPanelRowClicksAnywhere(t *testing.T) {
	cases := []struct {
		name string
		at   func(text ui.Rect) ui.Point
	}{
		{"名字中心", func(r ui.Rect) ui.Point { return r.Center() }},
		{"名字上方的行内留白", func(r ui.Rect) ui.Point { return ui.Point{X: r.Center().X, Y: r.Y - 6} }},
		{"名字下方的行内留白", func(r ui.Rect) ui.Point { return ui.Point{X: r.Center().X, Y: r.Y + r.H + 6} }},
		{"名字左侧的行内留白", func(r ui.Rect) ui.Point { return ui.Point{X: r.X - 6, Y: r.Center().Y} }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a := panelClickApp(t)
			tt := ui.NewTester(a.view, panelWidth, panelHeight)
			defer tt.Close()
			tt.Frame()
			// 点第二条：命中错误时执行的是第一条，名字就能暴露出来。
			text, ok := tt.Find("拉取最新代码")
			if !ok {
				t.Fatal("找不到命令行")
			}
			tt.ClickAt(c.at(text))
			if !waitRan(a) {
				t.Fatal("点击行内没有执行命令")
			}
			if got := a.history.Records()[0].CommandName; got != "拉取最新代码" {
				t.Fatalf("执行了别的命令：%s", got)
			}
		})
	}
}

// panelClickApp 造一个面板，命令用 true，好让点击的结果以历史记录为准。
func panelClickApp(t *testing.T) *app {
	t.Helper()
	a := newTestApp(t)
	git := "Git"
	seedTestSettings(a, config.Settings{
		Commands: []config.Command{
			{ID: "C1", Name: "查看改动", Command: "true", Group: &git},
			{ID: "C2", Name: "拉取最新代码", Command: "true", Group: &git},
		},
		GroupOrder: []string{git},
	})
	a.query = ui.NewSignal("")
	a.model = ui.NewSignalFunc(palette.Model{}, modelEqual)
	a.sel = ui.NewSignal("")
	a.auto = ui.NewSignalFunc(map[string]autoState{}, maps.Equal)
	a.handles = map[string]*runner.Handle{}
	a.history = history.Open(filepath.Join(t.TempDir(), "history.json"))
	a.rebuild()
	return a
}

// waitRan 等异步执行落账，报告点击是否真的跑了命令。
func waitRan(a *app) bool {
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if len(a.history.Records()) > 0 {
			return true
		}
		time.Sleep(10 * time.Millisecond)
	}
	return false
}
