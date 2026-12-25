// Package config 移植旧版 Swift 的 AppSettings / Command 模型与读写。
//
// 与旧版保持同一份 settings.json：字段名、默认值、省略规则、ISO8601 日期、
// 原子写与符号链接目标写入都与 Sources/App/AppSettings.swift 对齐。
package config

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Command 对应 Sources/App/Command.swift。
type Command struct {
	ID               string  `json:"id"`
	Name             string  `json:"name"`
	Command          string  `json:"command"`
	WorkingDirectory *string `json:"workingDirectory,omitempty"`
	Notification     bool    `json:"notification"`
	AutoExecute      bool    `json:"autoExecute"`
	Group            *string `json:"group,omitempty"`
	DirectExecution  bool    `json:"directExecution"`
	Hidden           bool    `json:"hidden"`
}

// NewCommand 返回带新 UUID 的命令，notification 默认 true（与旧版 init 默认值一致）。
func NewCommand(name, command string) Command {
	return Command{ID: NewUUID(), Name: name, Command: command, Notification: true}
}

// UnmarshalCommand 复刻 Old Command.init(from:)：id 非法/缺失时生成新 UUID，
// notification 缺省 true，其余布尔缺省 false。
func UnmarshalCommand(data []byte) (Command, error) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return Command{}, err
	}
	var c Command
	c.Notification = true
	for k, v := range raw {
		switch k {
		case "id":
			var s string
			if err := json.Unmarshal(v, &s); err == nil && IsUUID(s) {
				c.ID = strings.ToUpper(s)
			}
		case "name":
			if err := json.Unmarshal(v, &c.Name); err != nil {
				return Command{}, fmt.Errorf("commands.name: %w", err)
			}
		case "command":
			if err := json.Unmarshal(v, &c.Command); err != nil {
				return Command{}, fmt.Errorf("commands.command: %w", err)
			}
		case "workingDirectory":
			var s string
			if err := json.Unmarshal(v, &s); err == nil {
				c.WorkingDirectory = &s
			}
		case "notification":
			var b bool
			if err := json.Unmarshal(v, &b); err == nil {
				c.Notification = b
			}
		case "autoExecute":
			var b bool
			if err := json.Unmarshal(v, &b); err == nil {
				c.AutoExecute = b
			}
		case "group":
			var s string
			if err := json.Unmarshal(v, &s); err == nil {
				c.Group = &s
			}
		case "directExecution":
			var b bool
			if err := json.Unmarshal(v, &b); err == nil {
				c.DirectExecution = b
			}
		case "hidden":
			var b bool
			if err := json.Unmarshal(v, &b); err == nil {
				c.Hidden = b
			}
		}
	}
	if c.ID == "" {
		c.ID = NewUUID()
	}
	return c, nil
}

// Settings 对应 Sources/App/AppSettings.swift。
// Settings 对应 Sources/App/AppSettings.swift。
//
// 更新偏好（自动检查、跳过版本、上次检查时间）现在归 mygo 的 updater 插件，
// 存在它自己的 updater.json 里；这里只留一次性迁移用的标记和旧值。
type Settings struct {
	Commands []Command
	// PaletteResized 记「用户拖过面板尺寸」这一位：面板默认按内容自适应高度，
	// 拖过之后要停掉自适应，否则下次启动 fitPanelHeight 会把用户设的高度改回去。
	// 尺寸和位置本身不在这里——几何归 window-state.json（见 windowstate.go）。
	PaletteResized     bool
	DefaultInputSource *string
	LaunchAtLogin      bool
	GroupOrder         []string
	HiddenGroups       []string
	HideUngrouped      bool

	// UpdatesMigrated 为 true 表示旧版 autoCheckUpdates 已搬进 updater.json，
	// 之后不再读它。
	UpdatesMigrated bool

	// legacyAutoCheck 只承载旧版写下的 autoCheckUpdates，完成迁移后不再写回。
	legacyAutoCheck *bool
}

// LegacyAutoCheckUpdates 返回旧版 autoCheckUpdates 的取值，没写过则为 nil。
func (s Settings) LegacyAutoCheckUpdates() *bool { return s.legacyAutoCheck }

// DefaultSettings 与旧版 AppSettings() 的默认值一致。
//
// 更新相关的默认值不在这里：插件自己的默认是自动检查开着、自动下载关着。
func DefaultSettings() Settings {
	return Settings{}
}

// DecodeSettings 复刻 Swift decodeIfPresent 的宽松语义：缺失取默认值，
// 类型错误则报错（旧版解码失败会保留旧快照并提示）。
func DecodeSettings(data []byte) (Settings, error) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return Settings{}, err
	}
	s := DefaultSettings()
	if v, ok := raw["autoCheckUpdates"]; ok {
		// 旧版的自动检查开关，只留给迁移读一次，不再写回。
		var legacy bool
		if err := json.Unmarshal(v, &legacy); err != nil {
			return Settings{}, fmt.Errorf("autoCheckUpdates: %w", err)
		}
		s.legacyAutoCheck = &legacy
	}
	if v, ok := raw["updatesMigrated"]; ok {
		if err := json.Unmarshal(v, &s.UpdatesMigrated); err != nil {
			return Settings{}, fmt.Errorf("updatesMigrated: %w", err)
		}
	}
	if v, ok := raw["commands"]; ok {
		var list []json.RawMessage
		if err := json.Unmarshal(v, &list); err != nil {
			return Settings{}, fmt.Errorf("commands: %w", err)
		}
		s.Commands = make([]Command, 0, len(list))
		for i, item := range list {
			c, err := UnmarshalCommand(item)
			if err != nil {
				return Settings{}, fmt.Errorf("commands[%d]: %w", i, err)
			}
			s.Commands = append(s.Commands, c)
		}
	}
	if v, ok := raw["defaultInputSourceID"]; ok {
		var str string
		if err := json.Unmarshal(v, &str); err == nil {
			s.DefaultInputSource = &str
		}
	}
	if v, ok := raw["launchAtLogin"]; ok {
		if err := json.Unmarshal(v, &s.LaunchAtLogin); err != nil {
			return Settings{}, fmt.Errorf("launchAtLogin: %w", err)
		}
	}
	if v, ok := raw["groupOrder"]; ok {
		if err := json.Unmarshal(v, &s.GroupOrder); err != nil {
			return Settings{}, fmt.Errorf("groupOrder: %w", err)
		}
	}
	if v, ok := raw["hiddenGroups"]; ok {
		if err := json.Unmarshal(v, &s.HiddenGroups); err != nil {
			return Settings{}, fmt.Errorf("hiddenGroups: %w", err)
		}
	}
	if v, ok := raw["hideUngrouped"]; ok {
		if err := json.Unmarshal(v, &s.HideUngrouped); err != nil {
			return Settings{}, fmt.Errorf("hideUngrouped: %w", err)
		}
	}
	if v, ok := raw["paletteResized"]; ok {
		if err := json.Unmarshal(v, &s.PaletteResized); err != nil {
			return Settings{}, fmt.Errorf("paletteResized: %w", err)
		}
	}
	return s, nil
}

// EncodeSettings 复刻旧版 Encoder 的省略规则：hiddenGroups 空、hideUngrouped false、
// groupOrder 为 nil、未完成更新偏好迁移时不写。输出排序键 + 2 空格缩进。
func EncodeSettings(s Settings) ([]byte, error) {
	m := map[string]any{
		"commands":      s.Commands,
		"launchAtLogin": s.LaunchAtLogin,
	}
	if s.Commands == nil {
		m["commands"] = []Command{}
	}
	if s.DefaultInputSource != nil {
		m["defaultInputSourceID"] = *s.DefaultInputSource
	}
	if s.UpdatesMigrated {
		m["updatesMigrated"] = true
	}
	if s.GroupOrder != nil {
		m["groupOrder"] = s.GroupOrder
	}
	if len(s.HiddenGroups) > 0 {
		m["hiddenGroups"] = s.HiddenGroups
	}
	if s.HideUngrouped {
		m["hideUngrouped"] = true
	}
	if s.PaletteResized {
		m["paletteResized"] = true
	}
	var buf strings.Builder
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(m); err != nil {
		return nil, err
	}
	return []byte(buf.String()), nil
}

// Migrate 复刻 AppSettings.migrateIfNeeded：旧版假分组（echo 分隔符）迁移为 group 字段，
// 并修复重复命令 ID。返回是否发生改动。
func Migrate(s *Settings) bool {
	changed := migrateFakeGroups(s)
	if fixDuplicateIDs(s) {
		changed = true
	}
	return changed
}

func migrateFakeGroups(s *Settings) bool {
	var currentGroup *string
	var remove []int
	migrated := false
	for i := range s.Commands {
		c := &s.Commands[i]
		trimmedName := strings.TrimSpace(c.Name)
		if !c.Notification && strings.HasPrefix(strings.TrimSpace(c.Command), "echo") &&
			IsSeparatorCommand(c.Command) && trimmedName != "" && len([]rune(trimmedName)) < 30 {
			name := trimmedName
			currentGroup = &name
			remove = append(remove, i)
			migrated = true
		} else if currentGroup != nil && c.Group == nil {
			group := *currentGroup
			c.Group = &group
		}
	}
	if !migrated {
		return false
	}
	keep := s.Commands[:0]
	removeSet := make(map[int]bool, len(remove))
	for _, i := range remove {
		removeSet[i] = true
	}
	for i, c := range s.Commands {
		if !removeSet[i] {
			keep = append(keep, c)
		}
	}
	s.Commands = keep

	var order []string
	seen := map[string]bool{}
	for _, c := range s.Commands {
		if g := NormalizedGroup(c.Group); g != nil && !seen[*g] {
			seen[*g] = true
			order = append(order, *g)
		}
	}
	if len(order) > 0 {
		s.GroupOrder = order
	}
	return true
}

// IsSeparatorCommand 判断 echo 后是否全是重复分隔字符（-=#*. 与空格）。
func IsSeparatorCommand(command string) bool {
	content := strings.TrimSpace(command)
	if !strings.HasPrefix(content, "echo") {
		return false
	}
	after := strings.TrimSpace(content[4:])
	if len([]rune(after)) < 3 {
		return false
	}
	for _, r := range after {
		if !strings.ContainsRune("-=#*. ", r) {
			return false
		}
	}
	return true
}

func fixDuplicateIDs(s *Settings) bool {
	seen := map[string]bool{}
	fixed := false
	for i := range s.Commands {
		id := s.Commands[i].ID
		if seen[id] {
			s.Commands[i].ID = NewUUID()
			seen[s.Commands[i].ID] = true
			fixed = true
		} else {
			seen[id] = true
		}
	}
	return fixed
}

// TrimmedGroup 返回去空白后的分组名，空或 nil 返回 false（避免堆分配）。
func TrimmedGroup(raw *string) (string, bool) {
	if raw == nil {
		return "", false
	}
	t := strings.TrimSpace(*raw)
	if t == "" {
		return "", false
	}
	return t, true
}

// NormalizedGroup 复刻 CommandsManager.normalizedGroup：空/纯空白 → nil，否则 trim。
func NormalizedGroup(raw *string) *string {
	t, ok := TrimmedGroup(raw)
	if !ok {
		return nil
	}
	return &t
}

func (c Command) Equal(other Command) bool {
	return c.ID == other.ID &&
		c.Name == other.Name &&
		c.Command == other.Command &&
		strPtrVal(c.WorkingDirectory) == strPtrVal(other.WorkingDirectory) &&
		c.Notification == other.Notification &&
		c.AutoExecute == other.AutoExecute &&
		strPtrVal(c.Group) == strPtrVal(other.Group) &&
		c.DirectExecution == other.DirectExecution &&
		c.Hidden == other.Hidden
}

func strPtrVal(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// --- 文件读写 ---

// DefaultDir 与旧版 AppPaths 一致：~/.config/menu-bar-executor。
func DefaultDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "."
	}
	return filepath.Join(home, ".config", "menu-bar-executor")
}

func DefaultSettingsPath() string { return filepath.Join(DefaultDir(), "settings.json") }
func DefaultHistoryPath() string  { return filepath.Join(DefaultDir(), "history.json") }

// ResolveTarget 解析符号链接指向的真实写入目标（旧版 resolvedFilePath）。
func ResolveTarget(path string) string {
	if dest, err := os.Readlink(path); err == nil {
		if !filepath.IsAbs(dest) {
			dest = filepath.Join(filepath.Dir(path), dest)
		}
		path = dest
	}
	if real, err := filepath.EvalSymlinks(path); err == nil {
		return real
	}
	return filepath.Clean(path)
}

// LoadSettings 读盘、解码并迁移。文件不存在时返回默认值（旧版仅首次安装允许）。
func LoadSettings(path string) (Settings, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return DefaultSettings(), nil
		}
		return DefaultSettings(), err
	}
	s, err := DecodeSettings(data)
	if err != nil {
		return DefaultSettings(), err
	}
	if Migrate(&s) {
		if err := SaveSettings(path, s); err != nil {
			return s, err
		}
	}
	return s, nil
}

// SaveSettings 原子写：写同目录临时文件再 rename，跟随符号链接目标。
func SaveSettings(path string, s Settings) error {
	data, err := EncodeSettings(s)
	if err != nil {
		return err
	}
	target := ResolveTarget(path)
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	// CreateTemp 给的是 0600；沿用原文件权限（旧版用 0644 写），
	// 否则每次保存都会把用户 settings.json 的权限悄悄收窄。
	mode := os.FileMode(0o644)
	if info, err := os.Stat(target); err == nil {
		mode = info.Mode().Perm()
	}
	tmp, err := os.CreateTemp(filepath.Dir(target), ".settings-*.json")
	if err != nil {
		return err
	}
	if err := tmp.Chmod(mode); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, target)
}

// --- 时间与 UUID ---

// ParseISO8601 接受旧版 JSONEncoder.iso8601 的无小数秒格式。
func ParseISO8601(s string) (time.Time, error) {
	return time.Parse("2006-01-02T15:04:05Z07:00", s)
}

// FormatISO8601 与 Swift .iso8601 一致：UTC、无小数秒。
func FormatISO8601(t time.Time) string {
	return t.UTC().Format("2006-01-02T15:04:05Z")
}

// NewUUID 返回大写 v4 UUID（旧版写出的历史 id 即大写，比较时大小写不敏感）。
func NewUUID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	hexs := strings.ToUpper(hex.EncodeToString(b[:]))
	return hexs[0:8] + "-" + hexs[8:12] + "-" + hexs[12:16] + "-" + hexs[16:20] + "-" + hexs[20:32]
}

// IsUUID 校验 8-4-4-4-12 十六进制格式（大小写不敏感）。
func IsUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, r := range s {
		switch i {
		case 8, 13, 18, 23:
			if r != '-' {
				return false
			}
		default:
			if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')) {
				return false
			}
		}
	}
	return true
}
