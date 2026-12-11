// 命令库窗口的 frame 记忆：写 library.json，位置非法时回退居中。
package main

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
)

type frameState struct {
	X int `json:"x"`
	Y int `json:"y"`
	W int `json:"w"`
	H int `json:"h"`
}

func libraryPathFor(settingsPath string) string {
	return filepath.Join(filepath.Dir(settingsPath), "library.json")
}

func loadFrame(path string) (frameState, bool) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return frameState{}, false
	}
	var f frameState
	if err := json.Unmarshal(raw, &f); err != nil || f.W < 960 || f.H < 600 {
		return frameState{}, false
	}
	// 必须与任一屏幕相交，否则当作非法位置。
	r := mygo.Rectangle{X: f.X, Y: f.Y, Width: f.W, Height: f.H}
	if d := mygo.Screen.DisplayMatching(r); d.Bounds.Width == 0 || d.Bounds.Height == 0 {
		return frameState{}, false
	}
	return f, true
}

func saveFrame(path string, r mygo.Rectangle) {
	raw, err := json.Marshal(frameState{X: r.X, Y: r.Y, W: r.Width, H: r.Height})
	if err != nil {
		return
	}
	tmp := path + ".tmp"
	// 目录可能还不存在（首次运行）：先建目录，否则写 .tmp 直接失败，
	// 窗口 frame 每次都要重算。
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return
	}
	if err := os.WriteFile(tmp, append(raw, '\n'), 0o644); err != nil {
		return
	}
	_ = os.Rename(tmp, path)
}
