package main

import "testing"

// stubShowSettingsWindow 用一个只记录分区的假实现替换真实窗口渲染，
// 这样入口方法可以在测试里跑：不建窗口、不碰真实配置目录。
func stubShowSettingsWindow(t *testing.T) *[]string {
	t.Helper()
	var calls []string
	old := showSettingsWindow
	showSettingsWindow = func(su *settingsUI) { calls = append(calls, su.section.Peek()) }
	t.Cleanup(func() { showSettingsWindow = old })
	return &calls
}

// 托盘「设置」、⌘,、首次启动这些入口旧版都落在「设置」分区（route: .settings），
// 而不是命令库列表：落到命令库会让用户以为设置页没打开。
func TestSettingsEntriesOpenSettingsSection(t *testing.T) {
	a := newTestApp(t)
	calls := stubShowSettingsWindow(t)

	a.openSettings()

	if a.settingsUI == nil {
		t.Fatal("入口应初始化 settingsUI")
	}
	if got := a.settingsUI.section.Peek(); got != "settings" {
		t.Errorf("设置入口应打开 settings 分区, got %q", got)
	}
	if got := a.settingsUI.route.Peek(); got != "settings" {
		t.Errorf("设置入口应切到 settings 路由, got %q", got)
	}
	if len(*calls) != 1 || (*calls)[0] != "settings" {
		t.Errorf("应只渲染一次 settings 分区, got %v", *calls)
	}
}

// 面板空态的「打开命令库」「添加命令」按钮仍要落到命令库分区。
func TestCommandLibraryEntryOpensCommandsSection(t *testing.T) {
	a := newTestApp(t)
	calls := stubShowSettingsWindow(t)

	a.openCommandLibrary()

	if a.settingsUI == nil {
		t.Fatal("入口应初始化 settingsUI")
	}
	if got := a.settingsUI.section.Peek(); got != "commands" {
		t.Errorf("命令库入口应打开 commands 分区, got %q", got)
	}
	if got := a.settingsUI.route.Peek(); got != "all" {
		t.Errorf("命令库入口应切到 all 路由, got %q", got)
	}
	if len(*calls) != 1 || (*calls)[0] != "commands" {
		t.Errorf("应只渲染一次 commands 分区, got %v", *calls)
	}
}

// 执行历史入口保持不动，防止改分区映射时误伤。
func TestHistoryEntryOpensHistorySection(t *testing.T) {
	a := newTestApp(t)
	stubShowSettingsWindow(t)

	a.openHistory()

	if a.settingsUI == nil {
		t.Fatal("入口应初始化 settingsUI")
	}
	if got := a.settingsUI.section.Peek(); got != "history" {
		t.Errorf("历史入口应打开 history 分区, got %q", got)
	}
}
