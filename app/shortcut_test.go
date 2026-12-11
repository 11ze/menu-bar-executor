package main

import (
	"errors"
	"path/filepath"
	"testing"

	"menubar-executor/internal/config"
)

// newTestApp 只用临时目录里的配置路径构造 app，不建窗口、不注册真实快捷键。
func newTestApp(t *testing.T) *app {
	t.Helper()
	dir := t.TempDir()
	return &app{
		settingsPath: filepath.Join(dir, "settings.json"),
		shortcutPath: filepath.Join(dir, "shortcut.json"),
		settings:     config.DefaultSettings(),
	}
}

// stubShortcutRegistry 用一个假的注册表替换全局快捷键 API，记录每次调用。
func stubShortcutRegistry(t *testing.T) *[]string {
	t.Helper()
	var calls []string
	oldRegister, oldUnregister := registerGlobalShortcut, unregisterGlobalShortcut
	registerGlobalShortcut = func(acc string, _ func()) error {
		calls = append(calls, "register "+acc)
		return nil
	}
	unregisterGlobalShortcut = func(acc string) {
		calls = append(calls, "unregister "+acc)
	}
	t.Cleanup(func() { registerGlobalShortcut, unregisterGlobalShortcut = oldRegister, oldUnregister })
	return &calls
}

// 录制快捷键会先注销当前键；取消录制或重录同一个键时必须重新注册，
// 否则全局快捷键会永久失效（a.shortcut 还记着旧值，applyShortcut 直接早退）。
func TestRecordingSameShortcutReregisters(t *testing.T) {
	a := newTestApp(t)
	calls := stubShortcutRegistry(t)

	if err := a.applyShortcut("⌃⌥Space"); err != nil {
		t.Fatalf("首次注册: %v", err)
	}
	a.suspendShortcut()
	if a.registered != "" {
		t.Fatalf("挂起后应无已注册快捷键, got %q", a.registered)
	}
	if a.shortcut != "⌃⌥Space" {
		t.Fatalf("挂起不应丢掉用户意图, got %q", a.shortcut)
	}
	if err := a.applyShortcut("⌃⌥Space"); err != nil {
		t.Fatalf("重录同一键: %v", err)
	}
	if a.registered != "⌃⌥Space" {
		t.Fatalf("重录同一键必须重新注册, registered=%q", a.registered)
	}
	want := []string{"register ⌃⌥Space", "unregister ⌃⌥Space", "register ⌃⌥Space"}
	if len(*calls) != len(want) {
		t.Fatalf("calls: got %v want %v", *calls, want)
	}
	for i := range want {
		if (*calls)[i] != want[i] {
			t.Fatalf("calls: got %v want %v", *calls, want)
		}
	}
}

func TestApplyShortcutSwitchAndClear(t *testing.T) {
	a := newTestApp(t)
	calls := stubShortcutRegistry(t)

	if err := a.applyShortcut("⌃⌥Space"); err != nil {
		t.Fatal(err)
	}
	if err := a.applyShortcut("⌃⌥K"); err != nil {
		t.Fatal(err)
	}
	if a.shortcut != "⌃⌥K" || a.registered != "⌃⌥K" {
		t.Fatalf("切换后 shortcut=%q registered=%q", a.shortcut, a.registered)
	}
	if err := a.applyShortcut(""); err != nil {
		t.Fatal(err)
	}
	if a.shortcut != "" || a.registered != "" {
		t.Fatalf("清除后 shortcut=%q registered=%q", a.shortcut, a.registered)
	}
	want := []string{"register ⌃⌥Space", "unregister ⌃⌥Space", "register ⌃⌥K", "unregister ⌃⌥K"}
	if len(*calls) != len(want) {
		t.Fatalf("calls: got %v want %v", *calls, want)
	}
	for i := range want {
		if (*calls)[i] != want[i] {
			t.Fatalf("calls: got %v want %v", *calls, want)
		}
	}
	// 挂起没有已注册项时不应调用注销。
	before := len(*calls)
	a.suspendShortcut()
	if len(*calls) != before {
		t.Fatalf("空挂起不应有待办调用: %v", (*calls)[before:])
	}
}

// stubLoginItem 替换系统登录项 API；actual 为系统当前状态，setErr 模拟系统调用失败。
func stubLoginItem(t *testing.T, actual bool, setErr error) *[]bool {
	t.Helper()
	var calls []bool
	oldSet, oldOpen := setOpenAtLogin, openAtLogin
	setOpenAtLogin = func(open bool) error {
		calls = append(calls, open)
		if setErr != nil {
			return setErr
		}
		actual = open
		return nil
	}
	openAtLogin = func() bool { return actual }
	t.Cleanup(func() { setOpenAtLogin, openAtLogin = oldSet, oldOpen })
	return &calls
}

func TestReconcileLaunchAtLoginUsesSystemState(t *testing.T) {
	cases := []struct {
		name   string
		stored bool
		actual bool
		want   bool
	}{
		{name: "系统已禁用，settings 记着 true", stored: true, actual: false, want: false},
		{name: "系统已启用，settings 记着 false", stored: false, actual: true, want: true},
		{name: "一致时不动", stored: true, actual: true, want: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a := newTestApp(t)
			a.settings.LaunchAtLogin = tc.stored
			if err := a.saveSettings(a.settings); err != nil {
				t.Fatalf("准备配置文件: %v", err)
			}
			calls := stubLoginItem(t, tc.actual, nil)
			a.reconcileLaunchAtLogin()
			if a.settings.LaunchAtLogin != tc.want {
				t.Fatalf("内存 settings: got %v want %v", a.settings.LaunchAtLogin, tc.want)
			}
			onDisk, err := config.LoadSettings(a.settingsPath)
			if err != nil {
				t.Fatalf("读回配置文件: %v", err)
			}
			if onDisk.LaunchAtLogin != tc.want {
				t.Fatalf("落盘 settings: got %v want %v", onDisk.LaunchAtLogin, tc.want)
			}
			// reconcile 只读系统状态回写配置，不应反向改系统。
			if len(*calls) != 0 {
				t.Fatalf("不应调用系统设置 API: %v", *calls)
			}
		})
	}
}

func TestSyncLaunchAtLogin(t *testing.T) {
	a := newTestApp(t)
	calls := stubLoginItem(t, false, nil)
	if err := a.syncLaunchAtLogin(false); err != nil {
		t.Fatalf("与系统一致时不应报错: %v", err)
	}
	if len(*calls) != 0 {
		t.Fatalf("与系统一致时不应调用系统 API: %v", *calls)
	}
	if err := a.syncLaunchAtLogin(true); err != nil {
		t.Fatalf("开启: %v", err)
	}
	if len(*calls) != 1 || (*calls)[0] != true {
		t.Fatalf("calls: %v", *calls)
	}

	// 系统调用失败必须回报错误，让 commit 放弃落盘，避免 settings 记录一个未生效的 true。
	a = newTestApp(t)
	stubLoginItem(t, false, errors.New("需要批准"))
	if err := a.syncLaunchAtLogin(true); err == nil {
		t.Fatal("系统调用失败时应返回错误")
	}
}

// 配置目录还不存在时（首次运行、刚换 MBE_CONFIG_DIR），保存快捷键要自己建目录：
// 否则写 shortcut.json.tmp 直接失败，用户的呼出键下次启动又变回默认。
func TestSaveShortcutFileCreatesDir(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nested", "deeper", "shortcut.json")
	if err := saveShortcutFile(path, "⌃⌥Space"); err != nil {
		t.Fatalf("saveShortcutFile: %v", err)
	}
	if got, ok := loadShortcutFile(path); !ok || got != "⌃⌥Space" {
		t.Fatalf("loadShortcutFile = %q, %v", got, ok)
	}
}
