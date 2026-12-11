package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// mygo.json 是版本号的唯一来源（打包时写进 Info.plist），updates 段的公钥与
// 仓库地址决定「检查更新」能不能验签、能不能找到清单。任何一处漏掉，
// 装好的 App 就更新不了，用测试钉住。
func TestMygoJSONUpdatesConfigured(t *testing.T) {
	raw, err := os.ReadFile("mygo.json")
	if err != nil {
		t.Fatal(err)
	}
	var meta struct {
		Version string `json:"version"`
		Updates struct {
			PublicKey string `json:"publicKey"`
			GitHub    string `json:"github"`
			Deltas    *int   `json:"deltas"`
			Changelog string `json:"changelog"`
		} `json:"updates"`
	}
	if err := json.Unmarshal(raw, &meta); err != nil {
		t.Fatal(err)
	}
	if meta.Version == "" {
		t.Error("mygo.json 缺 version")
	}
	if meta.Updates.PublicKey == "" {
		t.Error("mygo.json 缺 updates.publicKey：打包出来的更新清单签不上，装好的 App 不会更新")
	}
	if meta.Updates.GitHub != "11ze/menu-bar-executor" {
		t.Errorf("updates.github = %q，应为 11ze/menu-bar-executor", meta.Updates.GitHub)
	}
	// 关掉 delta 更新：菜单栏应用每次都是整包替换，出 delta 只是多一堆资产。
	if meta.Updates.Deltas == nil || *meta.Updates.Deltas != 0 {
		t.Errorf("updates.deltas 应为 0，实际 %v", meta.Updates.Deltas)
	}
	// 更新说明与 Release 说明都取自这个文件；缺当前版本的段，mygo build 直接失败。
	if meta.Updates.Changelog == "" {
		t.Error("mygo.json 缺 updates.changelog")
	} else if data, err := os.ReadFile(meta.Updates.Changelog); err != nil {
		t.Errorf("读不到更新说明 %s：%v", meta.Updates.Changelog, err)
	} else if !strings.Contains(string(data), "## "+meta.Version) {
		t.Errorf("%s 缺 ## %s 段，打包会失败", meta.Updates.Changelog, meta.Version)
	}
}
