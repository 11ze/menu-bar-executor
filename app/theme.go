package main

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 统一冷石墨与毛玻璃视觉令牌：命令面板与命令库/历史/设置共用同一套中性色阶与钴蓝强调色，
// 浅/深双色文字对比度均由 theme_contrast_test.go 钉住 WCAG AA（>= 4.5:1）。
var (
	// 基础实底表面（命令库列表、卡片、离线/关闭透明效果时的回落底色）
	colSurface  = style.LightDark(style.RGB(0xff, 0xff, 0xff), style.RGB(0x1c, 0x1e, 0x24))
	colMaterial = style.LightDark(style.RGB(0xf7, 0xf8, 0xfb), style.RGB(0x17, 0x19, 0x1e))
	colSubtle   = style.LightDark(style.RGB(0xf2, 0xf4, 0xf8), style.RGB(0x14, 0x16, 0x1b))
	colChrome   = style.LightDark(style.RGB(0xee, 0xf0, 0xf5), style.RGB(0x22, 0x25, 0x2d))
	colLine     = style.LightDark(style.RGBA(0x17, 0x19, 0x1f, 0.09), style.RGBA(0xff, 0xff, 0xff, 0.09))
	colText     = style.LightDark(style.RGB(0x17, 0x19, 0x1f), style.RGB(0xf1, 0xf3, 0xf7))
	colMuted    = style.LightDark(style.RGB(0x5c, 0x63, 0x72), style.RGB(0x90, 0x98, 0xa8))

	// 强调色与半透明交互态（在毛玻璃和实底上均自然融合，不显得贴片生硬）
	colAccent          = style.RGB(0x00, 0x68, 0xe8)
	colSelectedText    = style.LightDark(style.RGB(0x00, 0x54, 0xbd), style.RGB(0x85, 0xbe, 0xff))
	colSelectedRow     = style.LightDark(style.RGB(0x00, 0x4e, 0xb0), style.RGB(0x9b, 0xca, 0xff))
	colSelection       = style.LightDark(style.RGBA(0x00, 0x68, 0xe8, 0.11), style.RGBA(0x3b, 0x8e, 0xf3, 0.22))
	colSelectionBorder = style.LightDark(style.RGBA(0x17, 0x19, 0x1f, 0.08), style.RGBA(0x85, 0xbe, 0xff, 0.24))
	colSideSel         = style.LightDark(style.RGBA(0x00, 0x68, 0xe8, 0.12), style.RGBA(0x3b, 0x8e, 0xf3, 0.22))
	colSideHover       = style.LightDark(style.RGBA(0x17, 0x19, 0x1f, 0.05), style.RGBA(0xff, 0xff, 0xff, 0.06))
	colRowHover        = style.LightDark(style.RGBA(0x17, 0x19, 0x1f, 0.045), style.RGBA(0xff, 0xff, 0xff, 0.055))
	colSuccess         = style.LightDark(style.RGB(0x14, 0x6c, 0x35), style.RGB(0x72, 0xdb, 0xa8))
	colFailure         = style.LightDark(style.RGB(0xb4, 0x23, 0x24), style.RGB(0xff, 0x9c, 0x97))
	colPanelBorder     = style.LightDark(style.RGBA(0x14, 0x18, 0x22, 0.12), style.RGBA(0xff, 0xff, 0xff, 0.14))

	// 命令面板浮层令牌：启用 VibrancyGlass 时在原生液态玻璃上叠加画板同档磨砂底幕（0.82 / 0.80），
	// 既保留液态玻璃边角折射与高光边，又彻底压住底层编辑器/网页文字干扰；离线渲染时回落到 colPanelSurface。
	colPanelSurface     = style.LightDark(style.RGB(0xfa, 0xfb, 0xfd), style.RGB(0x1a, 0x1c, 0x22))
	colPanelGlass       = style.LightDark(style.RGBA(0xfa, 0xfb, 0xfd, 0.82), style.RGBA(0x1a, 0x1c, 0x22, 0.80))
	colPanelHeader      = style.LightDark(style.RGB(0xff, 0xff, 0xff), style.RGB(0x1f, 0x22, 0x29))
	colPanelHeaderGlass = style.LightDark(style.RGBA(0xff, 0xff, 0xff, 0.28), style.RGBA(0xff, 0xff, 0xff, 0.045))
	colPanelRim         = style.LightDark(style.RGBA(0xff, 0xff, 0xff, 0.85), style.RGBA(0xff, 0xff, 0xff, 0.14))
	colPanelHitBg       = style.LightDark(style.RGBA(0x00, 0x68, 0xe8, 0.14), style.RGBA(0x3b, 0x8e, 0xf3, 0.28))
	colPanelHitText     = style.LightDark(style.RGB(0x00, 0x4e, 0xb0), style.RGB(0xa8, 0xd2, 0xff))

	// 命令库/设置窗口第一栏（侧栏）：比右侧内容区微亮一档，透光时保留轻盈磨砂提亮。
	colSideSurface = style.LightDark(style.RGB(0xfb, 0xfc, 0xfe), style.RGB(0x21, 0x24, 0x2c))
	colSideGlass   = style.LightDark(style.RGBA(0xff, 0xff, 0xff, 0.54), style.RGBA(0x2a, 0x2e, 0x38, 0.50))

	// 语义状态药丸（半透明玻璃着色，命令面板自动执行结果与历史详情共用）
	colPillOkBg      = style.LightDark(style.RGBA(0x15, 0x80, 0x3d, 0.09), style.RGBA(0x4c, 0xc3, 0x8a, 0.13))
	colPillOkBorder  = style.LightDark(style.RGBA(0x15, 0x80, 0x3d, 0.20), style.RGBA(0x4c, 0xc3, 0x8a, 0.24))
	colPillOkDot     = style.LightDark(style.RGB(0x15, 0x80, 0x3d), style.RGB(0x4c, 0xc3, 0x8a))
	colPillOkText    = style.LightDark(style.RGB(0x14, 0x6c, 0x35), style.RGB(0x72, 0xdb, 0xa8))
	colPillErrBg     = style.LightDark(style.RGBA(0xc8, 0x28, 0x29, 0.09), style.RGBA(0xf2, 0x6d, 0x68, 0.14))
	colPillErrBorder = style.LightDark(style.RGBA(0xc8, 0x28, 0x29, 0.22), style.RGBA(0xf2, 0x6d, 0x68, 0.26))
	colPillErrDot    = style.LightDark(style.RGB(0xc8, 0x28, 0x29), style.RGB(0xf2, 0x6d, 0x68))
	colPillErrText   = style.LightDark(style.RGB(0xb4, 0x23, 0x24), style.RGB(0xff, 0x9c, 0x97))
	colPillRunBg     = style.LightDark(style.RGBA(0x17, 0x19, 0x1f, 0.06), style.RGBA(0xff, 0xff, 0xff, 0.07))
	colPillRunBorder = style.LightDark(style.RGBA(0x17, 0x19, 0x1f, 0.10), style.RGBA(0xff, 0xff, 0xff, 0.11))
	colPillRunText   = style.LightDark(style.RGB(0x48, 0x4e, 0x5b), style.RGB(0xb0, 0xb7, 0xc4))

	// 键帽（按住 ⌘ 时出现的 ⌘1–⌘9）
	colKbdBg        = style.LightDark(style.RGBA(0xff, 0xff, 0xff, 0.80), style.RGBA(0xff, 0xff, 0xff, 0.07))
	colKbdBorder    = style.LightDark(style.RGBA(0x17, 0x19, 0x1f, 0.14), style.RGBA(0xff, 0xff, 0xff, 0.14))
	colKbdText      = style.LightDark(style.RGB(0x48, 0x4e, 0x5b), style.RGB(0xb0, 0xb7, 0xc4))
	colKbdSelBg     = style.LightDark(style.RGBA(0x00, 0x68, 0xe8, 0.14), style.RGBA(0x85, 0xbe, 0xff, 0.18))
	colKbdSelBorder = style.LightDark(style.RGBA(0x00, 0x68, 0xe8, 0.28), style.RGBA(0x85, 0xbe, 0xff, 0.34))
	colKbdSelText   = style.LightDark(style.RGB(0x00, 0x4e, 0xb0), style.RGB(0xb7, 0xd9, 0xff))

	// 空态图标槽
	colIconWellBg     = style.LightDark(style.RGBA(0x17, 0x19, 0x1f, 0.05), style.RGBA(0xff, 0xff, 0xff, 0.06))
	colIconWellBorder = style.LightDark(style.RGBA(0x17, 0x19, 0x1f, 0.09), style.RGBA(0xff, 0xff, 0xff, 0.10))
)

var colWhite = style.RGB(255, 255, 255)

// insetFocusThemes 是命令库窗口的主题：内嵌焦点环，其余照 mygo 默认跟随系统偏好。
//
// mygo 默认把焦点环画在控件外侧，多占 3pt（宽 2 + 外扩 1），聚焦的控件看起来比
// 未聚焦的宽：设置页里「全局快捷键」录制器和「面板输入法」下拉因此右边缘差 3pt。
// 环内嵌后聚焦不改变控件外沿，两者在静止和聚焦时都对齐。录制器的焦点落在它内部
// 的字段上，字段没有公开 API 改环偏移，只能换掉整个窗口主题。
//
// SetThemes 会让 mygo 停掉默认主题那次偏好跟随，所以这里用 Theme.WithPreferences
// 自己补一遍：mygo 的 followed 做的正是同一件事，跟随行为不变。缓存按 Preferences
// 值留存，值没变就不重设主题。
type insetThemes struct {
	prefs       ui.Preferences
	made        bool
	light, dark *ui.Theme
}

var insetFocusThemes insetThemes

// applyInsetFocusRing 把当前窗口的主题设为内嵌焦点环的版本，并跟随 p。
func applyInsetFocusRing(c *ui.Context, p ui.Preferences) {
	if !insetFocusThemes.made || insetFocusThemes.prefs != p {
		insetFocusThemes = insetThemes{
			prefs: p,
			made:  true,
			light: insetFocusRing(ui.LightTheme().WithPreferences(p)),
			dark:  insetFocusRing(ui.DarkTheme().WithPreferences(p)),
		}
	}
	c.SetThemes(insetFocusThemes.light, insetFocusThemes.dark)
}

// insetFocusRing 复制 t，把焦点环收紧到控件边缘内侧。
func insetFocusRing(t *ui.Theme) *ui.Theme {
	c := *t
	// 环宽 2，外扩 -2：环的外沿正好落在控件边缘，整圈画在控件内。
	c.FocusRingOffset = -2
	return &c
}
