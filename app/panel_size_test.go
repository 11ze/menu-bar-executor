package main

import (
	"os"
	"testing"

	"menubar-executor/internal/config"
)

// 拖过尺寸必须落盘：面板默认按内容自适应高度，标记丢了下次启动 fitPanelHeight
// 就会把用户设的高度改回去。尺寸本身不写 settings.json，几何归 window-state.json。
func TestSetPanelResizedPersists(t *testing.T) {
	a := newTestApp(t)

	a.setPanelResized(true)
	if got := readPaletteResized(t, a); !got {
		t.Fatal("拖过尺寸没有落盘")
	}

	a.setPanelResized(false)
	if got := readPaletteResized(t, a); got {
		t.Fatal("重置后标记还留在文件里")
	}
}

func readPaletteResized(t *testing.T, a *app) bool {
	t.Helper()
	data, err := os.ReadFile(a.settingsPath)
	if err != nil {
		t.Fatalf("读 settings.json: %v", err)
	}
	s, err := config.DecodeSettings(data)
	if err != nil {
		t.Fatalf("解析 settings.json: %v", err)
	}
	return s.PaletteResized
}
