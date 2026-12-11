package main

import (
	"errors"
	"os"
	"testing"

	"menubar-executor/internal/config"
)

// updatePrefCalls 记录测试期间交给 updater 插件的开关调用。
type updatePrefCalls struct {
	checks    []bool
	downloads []bool
}

// stubUpdatePrefs 用假入口替换插件，记录每次调用：测试不该真去读写 updater.json。
func stubUpdatePrefs(t *testing.T, checks, downloads bool) *updatePrefCalls {
	t.Helper()
	calls := &updatePrefCalls{}
	oldChecks, oldSetChecks := automaticChecks, setAutomaticChecks
	oldDownloads, oldSetDownloads := automaticDownloads, setAutomaticDownloads
	checksNow, downloadsNow := checks, downloads
	automaticChecks = func() bool { return checksNow }
	setAutomaticChecks = func(on bool) {
		calls.checks = append(calls.checks, on)
		checksNow = on
	}
	automaticDownloads = func() bool { return downloadsNow }
	setAutomaticDownloads = func(on bool) {
		calls.downloads = append(calls.downloads, on)
		downloadsNow = on
	}
	t.Cleanup(func() {
		automaticChecks, setAutomaticChecks = oldChecks, oldSetChecks
		automaticDownloads, setAutomaticDownloads = oldDownloads, oldSetDownloads
	})
	return calls
}

// 旧版把自动检查开关存在 settings.json 的 autoCheckUpdates 里，现在归插件。
// 迁移只做一次：搬完记上 updatesMigrated，否则每次启动都会把用户后来在
// 更新窗口里改的值盖回去。
func TestMigrateUpdatePreferences(t *testing.T) {
	a := newTestApp(t)
	calls := stubUpdatePrefs(t, true, false)
	// 旧版用户关掉了自动检查，用真实的 settings.json 内容走一遍解码。
	st, err := config.DecodeSettings([]byte(`{"autoCheckUpdates": false}`))
	if err != nil {
		t.Fatalf("DecodeSettings: %v", err)
	}
	a.settings = st

	a.migrateUpdatePreferences()

	if len(calls.checks) != 1 || calls.checks[0] {
		t.Fatalf("旧值 false 应搬给插件，实际调用: %v", calls.checks)
	}
	if !a.settings.UpdatesMigrated {
		t.Error("迁移后应记上 updatesMigrated")
	}
	saved, err := config.LoadSettings(a.settingsPath)
	if err != nil {
		t.Fatalf("LoadSettings: %v", err)
	}
	if !saved.UpdatesMigrated {
		t.Error("迁移标记应落盘")
	}

	// 再启动一次：插件里已是用户当前的选择，不能再被旧值覆盖。
	a.migrateUpdatePreferences()
	if len(calls.checks) != 1 {
		t.Errorf("迁移只该做一次，实际调用: %v", calls.checks)
	}
}

// 没写过旧字段的新用户不该被动过插件设置：插件自己的默认值说了算。
func TestMigrateUpdatePreferencesWithoutLegacy(t *testing.T) {
	a := newTestApp(t)
	calls := stubUpdatePrefs(t, true, false)

	a.migrateUpdatePreferences()

	if len(calls.checks) != 0 {
		t.Errorf("没有旧值就不该调插件，实际调用: %v", calls.checks)
	}
	if !a.settings.UpdatesMigrated {
		t.Error("迁移扫描过就该记上标记，免得每次都扫")
	}
}

// 设置文件解析失败时不写回，保护用户原文件。
func TestMigrateUpdatePreferencesKeepsBrokenSettings(t *testing.T) {
	a := newTestApp(t)
	stubUpdatePrefs(t, true, false)
	const broken = "{ not json"
	if err := os.WriteFile(a.settingsPath, []byte(broken), 0o644); err != nil {
		t.Fatal(err)
	}
	a.settings = config.DefaultSettings()
	a.settingsErr = errors.New("配置加载失败")

	a.migrateUpdatePreferences()

	got, err := os.ReadFile(a.settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != broken {
		t.Errorf("设置文件坏了不该重写: %q", got)
	}
}
