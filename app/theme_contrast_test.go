package main

// 主题色的对比度不变量。
//
// 已删除的 Swift 版 scripts/lint.sh 第 7 条曾把 theme.go 的色值与 site/tokens.css
// 逐一对照；站点原型后来删除，对端没了。这里改成检查色值本身必须满足的性质：
// 文字压在自己底色的对比度。
//
// 阈值取 WCAG 的两种：正文文字 4.5:1（AA），图标等非文字图形 3:1（1.4.11）。
// 换配色时只要对比度还够，测试就不拦；真正影响可读性的改动会失败。
//
// 每条组合都对应视图里真实同框的两处样式，出处写在注释里。没有同框的组合不要加，
// 否则断言的是想象出来的界面，改坏了真界面也不报错。

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
)

const (
	textMin    = 4.5 // WCAG AA 正文
	graphicMin = 3.0 // WCAG 1.4.11 非文字对比
)

// themePair 是一条「前景 / 背景」组合及它的最小对比度。
// 半透明背景会先按真实层叠叠在 base（缺省为 colPanelSurface）上再算对比度。
type themePair struct {
	name       string
	text, bg   s.Color
	base       s.Color
	min        float64
	provenance string
}

// themePairs 列出真实同框的组合。改这里的阈值或删掉一条之前，先看 provenance：
// 那是这条组合在视图里的出处，删掉它等于关掉那一处的护栏。
func themePairs() []themePair {
	return []themePair{
		// 命令库与设置窗口主体
		{"主文字 / 窗口底", colText, colSurface, colSurface, textMin, "library.go 列表与卡片文字"},
		{"主文字 / 底栏", colText, colChrome, colSurface, textMin, "library.go 底栏与搜索框文字"},
		{"主文字 / 材质底", colText, colMaterial, colMaterial, textMin, "library.go 侧栏与检查器"},
		{"主文字 / 浅底", colText, colSubtle, colSubtle, textMin, "library.go 设置页与代码块"},
		{"主文字 / 行悬停", colText, colRowHover, colPanelSurface, textMin, "main.go rowHover"},
		{"主文字 / 侧栏悬停", colText, colSideHover, colSideSurface, textMin, "library.go sidebarLib 悬停态"},
		{"主文字 / 行选中", colText, colSelection, colPanelSurface, textMin, "main.go rowSelected"},
		{"辅助文字 / 窗口底", colMuted, colSurface, colSurface, textMin, "library.go 辅助文字"},
		{"辅助文字 / 侧栏底", colMuted, colSideSurface, colSideSurface, textMin, "library.go 侧栏分组标题与图标"},
		{"辅助文字 / 面板底", colMuted, colPanelSurface, colPanelSurface, textMin, "main.go 分组名、空态描述"},
		{"辅助文字 / 底栏", colMuted, colChrome, colSurface, textMin, "library.go 底栏提示文字"},
		{"辅助文字 / 材质底", colMuted, colMaterial, colMaterial, textMin, "library.go libHint、libFieldLabel"},
		{"辅助文字 / 浅底", colMuted, colSubtle, colSubtle, textMin, "library.go libTag 与设置页提示"},
		{"命中文字 / 窗口底", colSelectedText, colSurface, colSurface, textMin, "library.go 强调文案"},
		{"命中文字 / 浅底", colSelectedText, colSubtle, colSubtle, textMin, "library.go libTagAuto"},
		{"选中行文字 / 行选中", colSelectedRow, colSelection, colSurface, textMin, "library.go 列表选中行"},
		{"选中行文字 / 侧栏选中", colSelectedRow, colSideSel, colSideSurface, textMin, "library.go 侧栏激活项"},
		{"按钮文字 / 强调色", colWhite, colAccent, colSurface, textMin, "library.go baseBtn 主按钮"},
		{"成功状态 / 窗口底", colSuccess, colSurface, colSurface, textMin, "成功文案"},
		{"失败状态 / 窗口底", colFailure, colSurface, colSurface, textMin, "失败文案"},
		{"侧栏图标 / 侧栏选中", colSelectedRow, colSideSel, colSideSurface, graphicMin, "library.go 侧栏激活图标"},

		// 命令面板浮层组合（半透明层叠在面板底色上）
		{"面板主文字 / 面板底", colText, colPanelSurface, colPanelSurface, textMin, "main.go 命令行名压面板底"},
		{"面板分类文字 / 面板底", colSelectedText, colPanelSurface, colPanelSurface, textMin, "main.go 分类行淡钴蓝标题"},
		{"面板命中文字 / 命中底", colPanelHitText, colPanelHitBg, colPanelSurface, textMin, "main.go 搜索命中片段高亮"},
		{"成功药丸文字 / 成功药丸底", colPillOkText, colPillOkBg, colPanelSurface, textMin, "main.go & library.go 成功状态药丸"},
		{"失败药丸文字 / 失败药丸底", colPillErrText, colPillErrBg, colPanelSurface, textMin, "main.go & library.go 失败状态药丸"},
		{"运行药丸文字 / 运行药丸底", colPillRunText, colPillRunBg, colPanelSurface, textMin, "main.go 执行中/无输出状态药丸"},
		{"键帽文字 / 键帽底", colKbdText, colKbdBg, colPanelSurface, textMin, "main.go ⌘1–⌘9 常态键帽"},
		{"选中键帽文字 / 选中键帽底", colKbdSelText, colKbdSelBg, colPanelSurface, textMin, "main.go ⌘1–⌘9 选中行键帽"},
	}
}

// sides 返回颜色在浅色与深色下的实际取值。
func sides(c s.Color) (light, dark s.Color) {
	if l, d, ok := c.Pair(); ok {
		return l, d
	}
	return c, c
}

// luminance 是 WCAG 的相对亮度。
func luminance(c s.Color) float64 {
	channel := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= 0.03928 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	return 0.2126*channel(c.R) + 0.7152*channel(c.G) + 0.0722*channel(c.B)
}

func contrast(a, b s.Color) float64 {
	la, lb := luminance(a), luminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// eachPair 在浅色、深色两种模式下逐条回调，半透明色按真实合成叠在底色上。
func eachPair(fn func(p themePair, mode string, text, bg s.Color)) {
	for _, p := range themePairs() {
		lightText, darkText := sides(p.text)
		lightBg, darkBg := sides(p.bg)
		lightBase, darkBase := sides(p.base)
		if lightBg.A < 255 {
			lightBg = lightBg.Over(lightBase)
		}
		if darkBg.A < 255 {
			darkBg = darkBg.Over(darkBase)
		}
		if lightText.A < 255 {
			lightText = lightText.Over(lightBg)
		}
		if darkText.A < 255 {
			darkText = darkText.Over(darkBg)
		}
		fn(p, "浅色", lightText, lightBg)
		fn(p, "深色", darkText, darkBg)
	}
}

func TestThemeContrast(t *testing.T) {
	eachPair(func(p themePair, mode string, text, bg s.Color) {
		if got := contrast(text, bg); got < p.min {
			t.Errorf("%s（%s）对比度 %.2f:1，低于要求的 %.1f:1；出处：%s",
				p.name, mode, got, p.min, p.provenance)
		}
	})
}

// TestThemeReportsContrast 把实测对比度打到日志里，换配色时方便核对。
func TestThemeReportsContrast(t *testing.T) {
	eachPair(func(p themePair, mode string, text, bg s.Color) {
		t.Logf("%-24s %s %6.2f:1（下限 %.1f）", p.name, mode, contrast(text, bg), p.min)
	})
}
