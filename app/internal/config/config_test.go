package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func mustDecode(t *testing.T, raw string) Settings {
	t.Helper()
	s, err := DecodeSettings([]byte(raw))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	return s
}

func TestDefaultsM01(t *testing.T) {
	s := mustDecode(t, `{"commands":[]}`)
	if s.AutoCheckUpdates != true || s.LaunchAtLogin != false || s.HideUngrouped != false ||
		len(s.HiddenGroups) != 0 || len(s.Commands) != 0 {
		t.Fatalf("defaults %+v", s)
	}
}

func TestUnknownKeysAndMissingIDM02(t *testing.T) {
	s := mustDecode(t, `{"commands":[{"name":"无 id","command":"true","extra":1}],"unknownTop":2}`)
	if len(s.Commands) != 1 {
		t.Fatalf("commands %d", len(s.Commands))
	}
	c := s.Commands[0]
	if !IsUUID(c.ID) {
		t.Fatalf("id %q", c.ID)
	}
	if !c.Notification {
		t.Fatal("notification must default true")
	}
	data, err := EncodeSettings(s)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"unknownTop", "extra"} {
		if strings.Contains(string(data), key) {
			t.Fatalf("encoded unknown key %q: %s", key, data)
		}
	}
}

func TestMigrateFakeGroupsM03(t *testing.T) {
	raw := `{
	  "commands": [
	    {"id":"10000000-0000-0000-0000-000000000001","name":"Git","command":"echo ----------","notification":false},
	    {"id":"10000000-0000-0000-0000-000000000002","name":"Git 状态","command":"git status"},
	    {"id":"10000000-0000-0000-0000-000000000003","name":"Git 拉取","command":"git pull"},
	    {"id":"10000000-0000-0000-0000-000000000004","name":"运维","command":"echo ==========","notification":false},
	    {"id":"10000000-0000-0000-0000-000000000005","name":"部署","command":"./deploy.sh"},
	    {"id":"10000000-0000-0000-0000-000000000002","name":"重复 ID","command":"true"},
	    {"id":"10000000-0000-0000-0000-000000000007","name":"不迁移","command":"echo ----- 不是分隔符","notification":true},
	    {"id":"10000000-0000-0000-0000-000000000008","name":"短","command":"echo ....","notification":false}
	  ],
	  "launchAtLogin": true, "autoCheckUpdates": false,
	  "hiddenGroups": ["工具"], "hideUngrouped": true,
	  "palettePosition": {"x": 100, "y": 200}, "paletteSize": {"width": 600, "height": 400},
	  "groupOrder": ["旧顺序"]
	}`
	s := mustDecode(t, raw)
	if !Migrate(&s) {
		t.Fatal("expected migration")
	}
	wantNames := []string{"Git 状态", "Git 拉取", "部署", "重复 ID", "不迁移"}
	wantGroups := []string{"Git", "Git", "运维", "运维", "运维"}
	if len(s.Commands) != len(wantNames) {
		t.Fatalf("count %d", len(s.Commands))
	}
	for i, c := range s.Commands {
		if c.Name != wantNames[i] {
			t.Fatalf("name[%d] %q", i, c.Name)
		}
		if g := NormalizedGroup(c.Group); g == nil || *g != wantGroups[i] {
			t.Fatalf("group[%d] %v", i, c.Group)
		}
		if !IsUUID(c.ID) {
			t.Fatalf("id[%d] %q", i, c.ID)
		}
	}
	if !reflect.DeepEqual(s.GroupOrder, []string{"Git", "运维"}) {
		t.Fatalf("groupOrder %v", s.GroupOrder)
	}
	if !s.LaunchAtLogin || s.AutoCheckUpdates || !s.HideUngrouped || !reflect.DeepEqual(s.HiddenGroups, []string{"工具"}) {
		t.Fatalf("preserved %+v", s)
	}
	if s.PalettePosition == nil || *s.PalettePosition != (Point{100, 200}) {
		t.Fatalf("position %+v", s.PalettePosition)
	}
	if s.PaletteSize == nil || *s.PaletteSize != (Size{600, 400}) {
		t.Fatalf("size %+v", s.PaletteSize)
	}
	// 重复 ID 被修复后，第二次迁移不再改动。
	if Migrate(&s) {
		t.Fatal("second migrate must be a no-op")
	}
}

func TestMigrateAlreadyGroupedM04(t *testing.T) {
	s := mustDecode(t, `{"commands":[
	  {"id":"20000000-0000-0000-0000-000000000001","name":"已迁移分组","command":"ls","group":"Git"},
	  {"id":"20000000-0000-0000-0000-000000000002","name":"第二条","command":"pwd","group":"Git"}
	],"groupOrder":["Git"]}`)
	if Migrate(&s) {
		t.Fatal("must not change")
	}
	if len(s.Commands) != 2 || *s.Commands[0].Group != "Git" {
		t.Fatalf("%+v", s.Commands)
	}
}

func TestRoundTripM05(t *testing.T) {
	s := mustDecode(t, `{"commands":[{"id":"30000000-0000-0000-0000-000000000001","name":"导出导入","command":"echo hi","group":"G"}],"paletteSize":{"width":640,"height":410}}`)
	data, err := EncodeSettings(s)
	if err != nil {
		t.Fatal(err)
	}
	back, err := DecodeSettings(data)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(s, back) {
		t.Fatalf("roundtrip\n%s\n%+v\n%+v", data, s, back)
	}
}

func TestEncodeOmissionRules(t *testing.T) {
	s := DefaultSettings()
	s.Commands = []Command{}
	data, err := EncodeSettings(s)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, key := range []string{"hiddenGroups", "hideUngrouped", "groupOrder", "skippedVersion", "lastUpdateCheckDate"} {
		if strings.Contains(text, key) {
			t.Fatalf("must omit %q: %s", key, text)
		}
	}
	if !strings.Contains(text, `"autoCheckUpdates": true`) || !strings.Contains(text, `"launchAtLogin": false`) {
		t.Fatalf("missing defaults: %s", text)
	}
}

func TestISO8601HasNoFraction(t *testing.T) {
	s := mustDecode(t, `{"commands":[],"lastUpdateCheckDate":"2026-12-10T09:00:00Z"}`)
	if s.LastUpdateCheckDate == nil {
		t.Fatal("date not decoded")
	}
	data, _ := EncodeSettings(s)
	if !strings.Contains(string(data), `"lastUpdateCheckDate": "2026-12-10T09:00:00Z"`) {
		t.Fatalf("bad date encoding: %s", data)
	}
}

func TestRealConfigRoundTrip(t *testing.T) {
	src := filepath.Join("..", "..", "..", "migration", "golden", "fixtures", "real-settings.json")
	if _, err := os.Stat(src); err != nil {
		src = DefaultSettingsPath()
	}
	raw, err := os.ReadFile(src)
	if err != nil {
		t.Skipf("real config unavailable: %v", err)
	}
	s, err := DecodeSettings(raw)
	if err != nil {
		t.Fatalf("decode real: %v", err)
	}
	if len(s.Commands) == 0 {
		t.Fatal("real config has no commands")
	}
	data, err := EncodeSettings(s)
	if err != nil {
		t.Fatal(err)
	}
	back, err := DecodeSettings(data)
	if err != nil {
		t.Fatalf("decode re-encoded: %v", err)
	}
	if !reflect.DeepEqual(s, back) {
		t.Fatalf("real config roundtrip differs")
	}
	// 旧版能读回的键必须还在（except 省略规则允许的默认值）。
	var generic map[string]any
	if err := json.Unmarshal(data, &generic); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"commands", "autoCheckUpdates", "launchAtLogin", "palettePosition", "paletteSize", "groupOrder", "hiddenGroups", "defaultInputSourceID", "lastUpdateCheckDate"} {
		if _, ok := generic[key]; !ok {
			t.Fatalf("lost key %q", key)
		}
	}
}

func TestSaveFollowsSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "real.json")
	link := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(target, []byte(`{"commands":[]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("real.json", link); err != nil {
		t.Fatal(err)
	}
	s := DefaultSettings()
	s.Commands = []Command{NewCommand("a", "true")}
	if err := SaveSettings(link, s); err != nil {
		t.Fatal(err)
	}
	info, err := os.Lstat(link)
	if err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("symlink replaced: %v %v", info, err)
	}
	loaded, err := LoadSettings(link)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Commands) != 1 || loaded.Commands[0].Name != "a" {
		t.Fatalf("target not updated: %+v", loaded.Commands)
	}
}

// 保存配置时保留原文件权限：用户把 settings.json 设成 0600 后，
// 重写不该把它放宽回 0644（里面存的是命令原文）。
func TestSaveSettingsKeepsFileMode(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(path, []byte(`{"commands":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	s := DefaultSettings()
	if err := SaveSettings(path, s); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Fatalf("mode = %04o, want 0600", got)
	}
	// 新文件按 0644 建。
	fresh := filepath.Join(dir, "fresh.json")
	if err := SaveSettings(fresh, s); err != nil {
		t.Fatal(err)
	}
	info, err = os.Stat(fresh)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o644 {
		t.Fatalf("new file mode = %04o, want 0644", got)
	}
}
