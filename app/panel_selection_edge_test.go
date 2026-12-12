package main

import (
	"image"
	"testing"

	"github.com/egoist/mygo/ui"
)

// 选中行的底色由面板自己画（colSelection，圆角 7）。mygo 的列表默认还会在选中行
// 上再叠一层强调色底（圆角 6），两个圆角对不上，四个角就会露出一道 1px 的蓝边，
// 在 Retina 上看起来就像选中行外面多了一圈莫名其妙的描边。
// 这里钉住「选中行四周只剩我们自己那层底色」：colSelection 与面板底色的蓝红差都在
// 25 以内（浅色下最大 22），阈值取 30 留余量；强调色混进来会远大于它。
func TestPanelChosenRowHasNoAccentEdge(t *testing.T) {
	a := panelClickApp(t)
	tt := ui.NewTester(a.view, panelWidth, panelHeight)
	defer tt.Close()
	tt.Frame()

	name, ok := tt.Find("查看改动")
	if !ok {
		t.Fatal("找不到选中的命令行")
	}
	img := tt.Image()
	// 行高 36，文字只有十几点，左右各留 22 点是行内留白加圆角，文字碰不到那里。
	centerY := int(name.Y + name.H/2)
	top, bottom := centerY-19, centerY+19
	// 左右两条竖带（含上下圆角）加四条边缘行：圆角半径对不上时四个角都会露蓝边，
	// 只扫左右竖带会漏掉上下边那两段。
	for y := top; y <= bottom; y++ {
		for _, band := range [][2]int{{2, 22}, {panelWidth - 22, panelWidth - 2}} {
			for x := band[0]; x < band[1]; x++ {
				assertNoAccentEdge(t, img, x, y)
			}
		}
	}
	for _, y := range []int{top, top + 1, bottom - 1, bottom} {
		for x := 2; x < panelWidth-2; x++ {
			assertNoAccentEdge(t, img, x, y)
		}
	}
}

// assertNoAccentEdge 断言这一点不是强调色混出来的。
// 判据是蓝红差：浅色下 colSelection 是 0xe4edfa（22）、面板底色 0xfdfdfe（1），
// 强调蓝压上去是 90 上下。tester 默认浅色（NewTester 不传 Preferences），判据按浅色配。
func assertNoAccentEdge(t *testing.T, img *image.RGBA, x, y int) {
	t.Helper()
	if c := img.RGBAAt(x, y); int(c.B)-int(c.R) > 30 {
		t.Fatalf("选中行边缘出现强调色像素 (%d,%d) = %v", x, y, c)
	}
}
