package main

import (
	"image"
	"maps"
	"testing"

	"github.com/egoist/mygo/ui"

	"menubar-executor/internal/config"
	"menubar-executor/internal/palette"
	"menubar-executor/internal/runner"
)

// panelTestApp 造一个只有信号、没有窗口的面板，配置里放两条同组命令。
func panelTestApp(t *testing.T) *app {
	t.Helper()
	a := newTestApp(t)
	git := "Git"
	seedTestSettings(a, config.Settings{
		Commands: []config.Command{
			{ID: "C1", Name: "查看改动", Command: "git status -sb", Notification: true, Group: &git},
			{ID: "C2", Name: "拉取最新代码", Command: "git pull --rebase", Notification: true, Group: &git},
		},
		GroupOrder: []string{git},
	})
	a.query = ui.NewSignal("")
	a.model = ui.NewSignalFunc(palette.Model{}, modelEqual)
	a.sel = ui.NewSignal("")
	a.auto = ui.NewSignalFunc(map[string]autoState{}, maps.Equal)
	a.handles = map[string]*runner.Handle{}
	a.rebuild()
	return a
}

// 面板必须把选中的行画出来：选中键要和列表行的 key 是同一个。
// 两者对不上时方向键、回车照样工作，但界面上看不出选中的是哪一行。
func TestPanelDrawsSelectedRow(t *testing.T) {
	a := panelTestApp(t)
	tt := ui.NewTester(a.view, panelWidth, panelHeight)
	defer tt.Close()
	tt.Frame()
	before := tt.Image()

	a.move(1)
	tt.Frame()
	after := tt.Image()

	// 选中行的底色约 600×36 像素，两行一起变；没有高亮时两张图完全一样。
	if n := diffPixels(before, after); n < 3000 {
		t.Fatalf("按 ↓ 后画面只差 %d 像素，选中高亮没有跟着移动", n)
	}
}

func TestPanelSelectedRowIsFlat(t *testing.T) {
	for _, tc := range []struct {
		name string
		dark bool
	}{
		{name: "浅色", dark: false},
		{name: "深色", dark: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := panelTestApp(t)
			tt := ui.NewTester(a.view, panelWidth, panelHeight)
			defer tt.Close()
			tt.SetDark(tc.dark)
			tt.Frame()

			r, ok := tt.Find("查看改动")
			if !ok {
				t.Fatal("找不到选中的命令行")
			}
			img := tt.Image()
			midX := panelWidth / 2
			centerY := int(r.Y + r.H/2)
			fill := img.RGBAAt(midX, centerY)
			bg := img.RGBAAt(midX, panelHeight-10)
			if fill == bg {
				t.Fatalf("选中行底色 %v 与面板底色 %v 相同，选中态未绘制", fill, bg)
			}

			fillRows := 0
			for y := centerY - 19; y <= centerY+19; y++ {
				px := img.RGBAAt(midX, y)
				if px == fill {
					fillRows++
					continue
				}
				if px != bg {
					t.Fatalf("选中行 (%d,%d) 出现非扁平像素 %v，预期仅含底色 %v 或面板底色 %v", midX, y, px, fill, bg)
				}
			}
			if fillRows < 36 {
				t.Fatalf("选中行实心填充高度仅 %dpx，预期至少 36px", fillRows)
			}
		})
	}
}

// diffPixels 统计两张同尺寸图片里颜色不同的像素数。
func diffPixels(x, y *image.RGBA) int {
	if x.Rect != y.Rect {
		return -1
	}
	n := 0
	for i := 0; i < len(x.Pix); i += 4 {
		if x.Pix[i] != y.Pix[i] || x.Pix[i+1] != y.Pix[i+1] || x.Pix[i+2] != y.Pix[i+2] || x.Pix[i+3] != y.Pix[i+3] {
			n++
		}
	}
	return n
}
