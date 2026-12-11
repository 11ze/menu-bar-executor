package main

import (
	"encoding/json"
	"os"
	"testing"
)

// appVersion 手写在 update.go，版本号另有一份在 mygo.json（打包时写进 Info.plist）。
// 两处漂移会让「检查更新」永远认为有新版或永远认为已是最新，用测试钉住。
func TestAppVersionMatchesMygoJSON(t *testing.T) {
	raw, err := os.ReadFile("mygo.json")
	if err != nil {
		t.Fatal(err)
	}
	var meta struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(raw, &meta); err != nil {
		t.Fatal(err)
	}
	if meta.Version != appVersion {
		t.Fatalf("mygo.json version = %q, update.go appVersion = %q", meta.Version, appVersion)
	}
}
