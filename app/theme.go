package main

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 颜色与排版令牌，对齐旧版 Sources/App/Views/InterfaceStyle.swift。
var (
	colSurface      = style.LightDark(style.RGB(0xfd, 0xfd, 0xfe), style.RGB(0x29, 0x2b, 0x30))
	colChrome       = style.LightDark(style.RGB(0xef, 0xf1, 0xf4), style.RGB(0x25, 0x27, 0x2c))
	colSubtle       = style.LightDark(style.RGB(0xf5, 0xf6, 0xf8), style.RGB(0x22, 0x24, 0x29))
	colMaterial     = style.LightDark(style.RGB(0xf6, 0xf8, 0xfb), style.RGB(0x25, 0x27, 0x2c))
	colLine         = style.LightDark(style.RGB(0xdc, 0xe0, 0xe6), style.RGB(0x40, 0x42, 0x49))
	colText         = style.LightDark(style.RGB(0x24, 0x26, 0x2b), style.RGB(0xf0, 0xf1, 0xf4))
	colMuted        = style.LightDark(style.RGB(0x62, 0x67, 0x72), style.RGB(0xac, 0xb1, 0xba))
	colSelectedText = style.LightDark(style.RGB(0x00, 0x68, 0xe8), style.RGB(0x83, 0xb9, 0xff))
	// colSelectedRow 是「被选中/强调」的文字色。它压在两处底色上：结果列表的选中行
	// （colSelection）和侧栏激活项（colSideSel），两处都要过 4.5:1。原来的浅色
	// 0x00,0x5e,0xcb 配侧栏底只有 4.49:1、深色 0x83,0xb9,0xff 只有 4.12:1，故各压/提一档，
	// 由 theme_contrast_test.go 钉住。
	colSelectedRow = style.LightDark(style.RGB(0x00, 0x5a, 0xc5), style.RGB(0x96, 0xc4, 0xff))
	colSelection   = style.LightDark(style.RGB(0xe4, 0xed, 0xfa), style.RGB(0x30, 0x45, 0x5f))
	colSideSel     = style.LightDark(style.RGB(0xcf, 0xdf, 0xf8), style.RGB(0x38, 0x4f, 0x6e))
	colSideHover   = style.LightDark(style.RGB(0xdd, 0xe7, 0xf4), style.RGB(0x2c, 0x3b, 0x4f))
	colRowHover    = style.LightDark(style.RGB(0xef, 0xf3, 0xf9), style.RGB(0x2a, 0x2e, 0x35))
	colAccent      = style.RGB(0, 104, 232)
	colSuccess     = style.LightDark(style.RGB(0x26, 0x77, 0x48), style.RGB(0x8c, 0xd9, 0xac))
	colFailure     = style.LightDark(style.RGB(0xbe, 0x3c, 0x36), style.RGB(0xff, 0x9d, 0x97))
	colPanelBorder = style.LightDark(style.RGB(211, 213, 216), style.RGB(58, 60, 64))
)

var colSwitchOff = style.LightDark(style.RGB(0xd8, 0xdc, 0xe2), style.RGB(0x4a, 0x4d, 0x55))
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
