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
	settingsPath := filepath.Join(dir, "settings.json")
	store := config.OpenStore(settingsPath)
	return &app{
		sys:          defaultSysDeps(),
		shortcuts:    newShortcutManager(filepath.Join(dir, "shortcut.json")),
		settingsPath: settingsPath,
		store:        store,
	}
}

func seedTestSettings(a *app, st config.Settings) {
	a.store = config.NewStore(a.settingsPath, st)
}

func stubShortcutRegistry(a *app) *[]string {
	var calls []string
	a.sys.registerGlobalShortcut = func(acc string, _ func()) error {
		calls = append(calls, "register "+acc)
		return nil
	}
	a.sys.unregisterGlobalShortcut = func(acc string) {
		calls = append(calls, "unregister "+acc)
	}
	return &calls
}

func TestRecordingSameShortcutReregisters(t *testing.T) {
	a := newTestApp(t)
	calls := stubShortcutRegistry(a)

	if err := a.applyShortcut("⌃⌥Space"); err != nil {
		t.Fatalf("首次注册: %v", err)
	}
	a.suspendShortcut()
	if a.shortcuts.registered != "" {
		t.Fatalf("挂起后应无已注册快捷键, got %q", a.shortcuts.registered)
	}
	if a.shortcuts.intent != "⌃⌥Space" {
		t.Fatalf("挂起不应丢掉用户意图, got %q", a.shortcuts.intent)
	}
	if err := a.applyShortcut("⌃⌥Space"); err != nil {
		t.Fatalf("重录同一键: %v", err)
	}
	if a.shortcuts.registered != "⌃⌥Space" {
		t.Fatalf("重录同一键必须重新注册, registered=%q", a.shortcuts.registered)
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
	calls := stubShortcutRegistry(a)

	if err := a.applyShortcut("⌃⌥Space"); err != nil {
		t.Fatal(err)
	}
	if err := a.applyShortcut("⌃⌥K"); err != nil {
		t.Fatal(err)
	}
	if a.shortcuts.intent != "⌃⌥K" || a.shortcuts.registered != "⌃⌥K" {
		t.Fatalf("切换后 shortcut=%q registered=%q", a.shortcuts.intent, a.shortcuts.registered)
	}
	if err := a.applyShortcut(""); err != nil {
		t.Fatal(err)
	}
	if a.shortcuts.intent != "" || a.shortcuts.registered != "" {
		t.Fatalf("清除后 shortcut=%q registered=%q", a.shortcuts.intent, a.shortcuts.registered)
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

func stubLoginItem(a *app, actual bool, setErr error) *[]bool {
	var calls []bool
	a.sys.setOpenAtLogin = func(open bool) error {
		calls = append(calls, open)
		if setErr != nil {
			return setErr
		}
		actual = open
		return nil
	}
	a.sys.openAtLogin = func() bool { return actual }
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
			if err := a.store.Replace(config.Settings{LaunchAtLogin: tc.stored}); err != nil {
				t.Fatalf("准备配置文件: %v", err)
			}
			calls := stubLoginItem(a, tc.actual, nil)
			a.reconcileLaunchAtLogin()
			if got := a.store.Current().LaunchAtLogin; got != tc.want {
				t.Fatalf("内存 settings: got %v want %v", got, tc.want)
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
	calls := stubLoginItem(a, false, nil)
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

	a = newTestApp(t)
	stubLoginItem(a, false, errors.New("需要批准"))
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
