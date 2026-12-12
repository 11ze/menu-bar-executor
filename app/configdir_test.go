package main

import (
	"testing"

	"github.com/egoist/mygo"

	"menubar-executor/internal/config"
)

// updater 的 updater.json 不在 settings.json 里：它走 mygo 的用户数据目录
// （~/Library/Application Support/<app>）。MBE_CONFIG_DIR 必须把它一起指过去，
// 否则测试和灰度跑会写真实配置。
func TestConfigDirIsolatesUserData(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("MBE_CONFIG_DIR", dir)
	t.Cleanup(func() { mygo.App.SetPath(mygo.PathUserData, "") })

	if got := configDir(); got != dir {
		t.Errorf("configDir() = %q，want %q", got, dir)
	}
	got, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		t.Fatalf("Path(PathUserData): %v", err)
	}
	if got != dir {
		t.Errorf("用户数据目录 = %q，want %q：updater.json 会写到真实配置", got, dir)
	}
}

// 没设 MBE_CONFIG_DIR 时用默认配置目录，并且不动框架的用户数据目录。
func TestConfigDirDefaultsWhenUnset(t *testing.T) {
	t.Setenv("MBE_CONFIG_DIR", "")
	t.Cleanup(func() { mygo.App.SetPath(mygo.PathUserData, "") })

	if got, want := configDir(), config.DefaultDir(); got != want {
		t.Errorf("configDir() = %q，want %q", got, want)
	}
}
