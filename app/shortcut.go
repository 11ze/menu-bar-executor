package main

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"
)

type shortcutFile struct {
	Accelerator string `json:"accelerator"`
}

// shortcutManager 持有用户意图（intent）与实际已注册键（registered）：
// 录制期间 registered 会被临时清空，早退判定必须看 registered 才能在重录同一键时重新注册。
type shortcutManager struct {
	path       string
	intent     string
	registered string
}

func newShortcutManager(path string) *shortcutManager {
	return &shortcutManager{path: path}
}

func (m *shortcutManager) resolve() string {
	if v, ok := loadShortcutFile(m.path); ok {
		return v
	}
	return oldShortcut()
}

func (m *shortcutManager) registerInitial(register func(string, func()) error, trigger func()) {
	want := m.resolve()
	if want == "" {
		return
	}
	if err := register(want, trigger); err != nil {
		log.Printf("注册快捷键 %s 失败: %v", want, err)
		return
	}
	m.intent = want
	m.registered = want
}

func (m *shortcutManager) suspend(unregister func(string)) {
	if m.registered == "" {
		return
	}
	unregister(m.registered)
	m.registered = ""
}

func (m *shortcutManager) apply(acc string, register func(string, func()) error, unregister func(string), trigger func()) error {
	acc = strings.TrimSpace(acc)
	if m.registered != "" && m.registered != acc {
		unregister(m.registered)
		m.registered = ""
	}
	if acc == "" {
		m.intent = ""
		if err := saveShortcutFile(m.path, ""); err != nil {
			log.Printf("写快捷键失败: %v", err)
		}
		return nil
	}
	if acc == m.registered {
		m.intent = acc
		return saveShortcutFile(m.path, acc)
	}
	if err := register(acc, trigger); err != nil {
		return errors.New("注册失败: " + err.Error())
	}
	m.intent = acc
	m.registered = acc
	if err := saveShortcutFile(m.path, acc); err != nil {
		log.Printf("写快捷键失败: %v", err)
	}
	return nil
}

func (a *app) shortcutToApply() string {
	return a.shortcuts.resolve()
}

func (a *app) registerShortcut() {
	a.shortcuts.registerInitial(a.sys.registerGlobalShortcut, a.toggle)
}

func (a *app) suspendShortcut() {
	a.shortcuts.suspend(a.sys.unregisterGlobalShortcut)
}

func (a *app) applyShortcut(acc string) error {
	return a.shortcuts.apply(acc, a.sys.registerGlobalShortcut, a.sys.unregisterGlobalShortcut, a.toggle)
}

func loadShortcutFile(path string) (string, bool) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", false
	}
	var f shortcutFile
	if err := json.Unmarshal(raw, &f); err != nil {
		return "", false
	}
	return strings.TrimSpace(f.Accelerator), true
}

func saveShortcutFile(path, accelerator string) error {
	raw, err := json.MarshalIndent(shortcutFile{Accelerator: accelerator}, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(tmp, append(raw, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func shortcutPathFor(settingsPath string) string {
	return filepath.Join(filepath.Dir(settingsPath), "shortcut.json")
}

func parseAccelerator(acc string) ui.KeyShortcut {
	k, err := ui.ParseKeyShortcut(acc)
	if err != nil {
		return ui.KeyShortcut{}
	}
	return k
}

func oldShortcut() string {
	out, err := exec.Command("defaults", "read", oldBundleID, "KeyboardShortcuts_commandPalette").Output()
	if err != nil {
		return ""
	}
	var raw struct {
		CarbonKeyCode   int `json:"carbonKeyCode"`
		CarbonModifiers int `json:"carbonModifiers"`
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(string(out))), &raw); err != nil {
		return ""
	}
	key, ok := carbonKeys[raw.CarbonKeyCode]
	if !ok {
		return ""
	}
	var parts []string
	for _, m := range []struct {
		bit  int
		name string
	}{{256, "Cmd"}, {4096, "Ctrl"}, {2048, "Alt"}, {512, "Shift"}} {
		if raw.CarbonModifiers&m.bit != 0 {
			parts = append(parts, m.name)
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return strings.Join(append(parts, strings.ToUpper(key)), "+")
}

var carbonKeys = map[int]string{
	0: "a", 1: "s", 2: "d", 3: "f", 4: "h", 5: "g", 6: "z", 7: "x", 8: "c", 9: "v",
	11: "b", 12: "q", 13: "w", 14: "e", 15: "r", 16: "y", 17: "t",
	18: "1", 19: "2", 20: "3", 21: "4", 22: "6", 23: "5", 24: "=", 25: "9", 26: "7",
	27: "-", 28: "8", 29: "0", 30: "]", 31: "o", 32: "u", 33: "[", 34: "i", 35: "p",
	37: "l", 38: "j", 39: "'", 40: "k", 41: ";", 42: "\\", 43: ",", 44: "/", 45: "n",
	46: "m", 47: ".",
}
