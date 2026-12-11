// 呼出快捷键的持久化与注册。旧版存在 UserDefaults（KeyboardShortcuts），
// 新版写独立文件 shortcut.json，不动旧版配置；首次启动仍从旧 defaults 迁移。
package main

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type shortcutFile struct {
	Accelerator string `json:"accelerator"`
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
	// 目录可能还不存在（首次运行、刚换配置目录）：先建目录，
	// 否则写 .tmp 直接失败，快捷键保存静默丢失。
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(tmp, append(raw, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// shortcutToApply 决定启动时注册哪个快捷键：新版文件优先，其次旧版 defaults，
// 都没有就不注册（旧版本身无内置默认值）。
func (a *app) shortcutToApply() string {
	if v, ok := loadShortcutFile(a.shortcutPath); ok {
		return v
	}
	return oldShortcut()
}

// 全局快捷键 API 抽成包级变量，便于测试替换（真实调用要走系统 API）。
var (
	registerGlobalShortcut   = mygo.GlobalShortcut.Register
	unregisterGlobalShortcut = mygo.GlobalShortcut.Unregister
)

// suspendShortcut 在录制快捷键期间注销当前键，但保留 a.shortcut 作为「用户想用哪个键」：
// 取消录制或重录同一个键时 applyShortcut 会按意图重新注册。
func (a *app) suspendShortcut() {
	if a.registered == "" {
		return
	}
	unregisterGlobalShortcut(a.registered)
	a.registered = ""
}

// applyShortcut 切换全局快捷键并落盘；空串表示清除。
// a.shortcut 是用户意图，a.registered 是实际已注册的键：录制期间两者会短暂不一致，
// 因此早退判断必须看 a.registered，否则重录同一个键会永远注册不上。
func (a *app) applyShortcut(acc string) error {
	acc = strings.TrimSpace(acc)
	if a.registered != "" && a.registered != acc {
		unregisterGlobalShortcut(a.registered)
		a.registered = ""
	}
	if acc == "" {
		a.shortcut = ""
		if err := saveShortcutFile(a.shortcutPath, ""); err != nil {
			log.Printf("写快捷键失败: %v", err)
		}
		return nil
	}
	if acc == a.registered {
		a.shortcut = acc
		return saveShortcutFile(a.shortcutPath, acc)
	}
	if err := registerGlobalShortcut(acc, a.toggle); err != nil {
		return errors.New("注册失败: " + err.Error())
	}
	a.shortcut = acc
	a.registered = acc
	if err := saveShortcutFile(a.shortcutPath, acc); err != nil {
		log.Printf("写快捷键失败: %v", err)
	}
	return nil
}

// shortcutPathFor 与 settings.json 同目录。
func shortcutPathFor(settingsPath string) string {
	return filepath.Join(filepath.Dir(settingsPath), "shortcut.json")
}

// parseAccelerator 把持久化的加速键解析成录制控件要的信号值。
func parseAccelerator(acc string) ui.KeyShortcut {
	k, err := ui.ParseKeyShortcut(acc)
	if err != nil {
		return ui.KeyShortcut{}
	}
	return k
}
