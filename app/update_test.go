package main

import (
	"os"
	"testing"

	"menubar-executor/internal/config"
)

type updatePrefCalls struct {
	checks    []bool
	downloads []bool
}

func stubUpdatePrefs(a *app, checks, downloads bool) *updatePrefCalls {
	calls := &updatePrefCalls{}
	checksNow, downloadsNow := checks, downloads
	a.sys.automaticChecks = func() bool { return checksNow }
	a.sys.setAutomaticChecks = func(on bool) {
		calls.checks = append(calls.checks, on)
		checksNow = on
	}
	a.sys.automaticDownloads = func() bool { return downloadsNow }
	a.sys.setAutomaticDownloads = func(on bool) {
		calls.downloads = append(calls.downloads, on)
		downloadsNow = on
	}
	return calls
}

func TestMigrateUpdatePreferences(t *testing.T) {
	a := newTestApp(t)
	calls := stubUpdatePrefs(a, true, false)
	if err := os.WriteFile(a.settingsPath, []byte(`{"autoCheckUpdates": false}`), 0o644); err != nil {
		t.Fatal(err)
	}
	a.loadSettings()

	a.migrateUpdatePreferences()

	if len(calls.checks) != 1 || calls.checks[0] {
		t.Fatalf("旧值 false 应搬给插件，实际调用: %v", calls.checks)
	}
	if !a.store.Current().UpdatesMigrated {
		t.Error("迁移后应记上 updatesMigrated")
	}
	saved, err := config.LoadSettings(a.settingsPath)
	if err != nil {
		t.Fatalf("LoadSettings: %v", err)
	}
	if !saved.UpdatesMigrated {
		t.Error("迁移标记应落盘")
	}

	a.migrateUpdatePreferences()
	if len(calls.checks) != 1 {
		t.Errorf("迁移只该做一次，实际调用: %v", calls.checks)
	}
}

func TestMigrateUpdatePreferencesWithoutLegacy(t *testing.T) {
	a := newTestApp(t)
	calls := stubUpdatePrefs(a, true, false)

	a.migrateUpdatePreferences()

	if len(calls.checks) != 0 {
		t.Errorf("没有旧值就不该调插件，实际调用: %v", calls.checks)
	}
	if !a.store.Current().UpdatesMigrated {
		t.Error("迁移扫描过就该记上标记，免得每次都扫")
	}
}

func TestMigrateUpdatePreferencesKeepsBrokenSettings(t *testing.T) {
	a := newTestApp(t)
	stubUpdatePrefs(a, true, false)
	const broken = "{ not json"
	if err := os.WriteFile(a.settingsPath, []byte(broken), 0o644); err != nil {
		t.Fatal(err)
	}
	a.loadSettings()

	a.migrateUpdatePreferences()

	got, err := os.ReadFile(a.settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != broken {
		t.Errorf("设置文件坏了不该重写: %q", got)
	}
}
