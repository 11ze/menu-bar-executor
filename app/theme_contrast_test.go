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
type themePair struct {
	name       string
	text, bg   s.Color
	min        float64
	provenance string
}

// themePairs 列出真实同框的组合。改这里的阈值或删掉一条之前，先看 provenance：
// 那是这条组合在视图里的出处，删掉它等于关掉那一处的护栏。
func themePairs() []themePair {
	return []themePair{
		// 面板主体：main.go 的 name / status / badge 压 windowSurface。
		{"主文字 / 窗口底", colText, colSurface, textMin, "main.go name、status 压面板底"},
		{"主文字 / 底栏", colText, colChrome, textMin, "main.go 底栏文字压 footSpace 同族底色"},
		{"主文字 / 材质底", colText, colMaterial, textMin, "library.go 侧栏与设置页压 colMaterial"},
		{"主文字 / 行悬停", colText, colRowHover, textMin, "main.go rowHover"},
		{"主文字 / 侧栏悬停", colText, colSideHover, textMin, "library.go sidebarLib 的 nav() 悬停态"},
		{"主文字 / 行选中", colText, colSelection, textMin, "main.go rowSelected"},
		{"辅助文字 / 窗口底", colMuted, colSurface, textMin, "main.go status、badge、emptyDesc"},
		{"辅助文字 / 底栏", colMuted, colChrome, textMin, "底栏提示文字"},
		{"辅助文字 / 材质底", colMuted, colMaterial, textMin, "library.go libHint、libFieldLabel"},
		{"辅助文字 / 行悬停", colMuted, colRowHover, textMin, "main.go status 压在悬停行上"},
		{"辅助文字 / 浅底", colMuted, colSubtle, textMin, "library.go libTag 的底"},
		{"命中文字 / 窗口底", colSelectedText, colSurface, textMin, "main.go nameHit（搜索命中片段）"},
		{"命中文字 / 行悬停", colSelectedText, colRowHover, textMin, "同上，压在悬停行上"},
		{"命中文字 / 浅底", colSelectedText, colSubtle, textMin, "library.go libTagAuto"},
		{"选中行文字 / 行选中", colSelectedRow, colSelection, textMin, "main.go selName、badgeSelected"},
		{"选中行文字 / 侧栏选中", colSelectedRow, colSideSel, textMin, "library.go sidebarLib 的激活项文字"},
		{"按钮文字 / 强调色", colWhite, colAccent, textMin, "library.go baseBtn 主按钮"},
		{"成功状态 / 窗口底", colSuccess, colSurface, textMin, "main.go statusDot 成功态"},
		{"失败状态 / 窗口底", colFailure, colSurface, textMin, "main.go statusFailed"},
		// 图标不是文字，按 3:1 要求。侧栏激活项里的 libNavIcon 仍是 colMuted。
		{"侧栏图标 / 侧栏选中", colMuted, colSideSel, graphicMin, "library.go libNavIcon 压在激活项底色上"},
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

// eachPair 在浅色、深色两种模式下逐条回调，避免两个测试各写一遍循环。
func eachPair(fn func(p themePair, mode string, text, bg s.Color)) {
	for _, p := range themePairs() {
		lightText, darkText := sides(p.text)
		lightBg, darkBg := sides(p.bg)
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
