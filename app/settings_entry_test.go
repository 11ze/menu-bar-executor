package main

import (
	"testing"

	"menubar-executor/internal/library"
)

func stubShowSettingsWindow(a *app) *[]library.Route {
	var calls []library.Route
	a.sys.showSettingsWindow = func(su *settingsUI) { calls = append(calls, su.route.Peek()) }
	return &calls
}

func TestFirstRunOpensSettingsSection(t *testing.T) {
	a := newTestApp(t)
	calls := stubShowSettingsWindow(a)

	a.openSettings()

	if a.settingsUI == nil {
		t.Fatal("入口应初始化 settingsUI")
	}
	if got := a.settingsUI.route.Peek(); got != library.SettingsRoute() {
		t.Errorf("首次启动应切到 settings 路由, got %+v", got)
	}
	if len(*calls) != 1 || (*calls)[0] != library.SettingsRoute() {
		t.Errorf("应只渲染一次 settings 路由, got %+v", *calls)
	}
}

func TestSettingsEntriesOpenAllCommands(t *testing.T) {
	a := newTestApp(t)
	calls := stubShowSettingsWindow(a)

	a.openLibraryWindow()

	if a.settingsUI == nil {
		t.Fatal("入口应初始化 settingsUI")
	}
	if got := a.settingsUI.route.Peek(); got != library.AllRoute() {
		t.Errorf("设置入口应切到 all 路由, got %+v", got)
	}
	if len(*calls) != 1 || (*calls)[0] != library.AllRoute() {
		t.Errorf("应只渲染一次 all 路由, got %+v", *calls)
	}
}

func TestSettingsEntryKeepsRouteWhenWindowOpen(t *testing.T) {
	cases := []struct {
		name  string
		route library.Route
	}{
		{"all", library.AllRoute()},
		{"group:开发", library.GroupRoute("开发")},
		{"history", library.HistoryRoute()},
		{"settings", library.SettingsRoute()},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a := newTestApp(t)
			calls := stubShowSettingsWindow(a)
			a.openLibraryWindow()
			*calls = nil
			a.settingsUI.route.Set(tc.route)
			a.settingsUI.listQ.Set("部署")
			a.sys.settingsWindowVisible = func(*settingsUI) bool { return true }

			a.openLibraryWindow()

			if got := a.settingsUI.route.Peek(); got != tc.route {
				t.Errorf("窗口已开着不应切路由, got %+v", got)
			}
			if got := a.settingsUI.listQ.Peek(); got != "部署" {
				t.Errorf("窗口已开着不应清搜索词, got %q", got)
			}
			if len(*calls) != 1 || (*calls)[0] != tc.route {
				t.Errorf("应只把窗口提到前台, got %+v", *calls)
			}
		})
	}
}

func TestCommandLibraryEntryOpensCommandsSection(t *testing.T) {
	a := newTestApp(t)
	calls := stubShowSettingsWindow(a)

	a.openCommandLibrary()

	if a.settingsUI == nil {
		t.Fatal("入口应初始化 settingsUI")
	}
	if got := a.settingsUI.route.Peek(); got != library.AllRoute() {
		t.Errorf("命令库入口应切到 all 路由, got %+v", got)
	}
	if len(*calls) != 1 || (*calls)[0] != library.AllRoute() {
		t.Errorf("应只渲染一次 all 路由, got %+v", *calls)
	}
}

func TestOpenAndAddCommandCreatesAndSelectsNewDraft(t *testing.T) {
	a := newTestApp(t)
	calls := stubShowSettingsWindow(a)

	a.openAndAddCommand()

	if len(*calls) != 1 || (*calls)[0] != library.AllRoute() {
		t.Fatalf("应只打开一次命令库窗口, got %+v", *calls)
	}
	su := a.settingsUI
	if su == nil || len(su.cards) != 1 {
		t.Fatalf("应新增 1 张命令卡片")
	}
	if got := su.selCmd.Peek(); got != su.cards[0].id {
		t.Errorf("应选中新建命令 %q, got %q", su.cards[0].id, got)
	}
	if got := su.listQ.Peek(); got != "" {
		t.Errorf("新增后应清空列表搜索词, got %q", got)
	}
	if !su.dirty() {
		t.Error("未保存的新增命令应标为未保存")
	}
}

func TestHistoryEntryOpensHistorySection(t *testing.T) {
	a := newTestApp(t)
	stubShowSettingsWindow(a)

	a.openSettingsRoute(library.HistoryRoute())

	if a.settingsUI == nil {
		t.Fatal("入口应初始化 settingsUI")
	}
	if got := a.settingsUI.route.Peek(); got != library.HistoryRoute() {
		t.Errorf("历史入口应打开 history 路由, got %+v", got)
	}
}
