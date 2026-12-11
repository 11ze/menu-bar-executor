package main

import (
	"log"
	"path/filepath"
	"slices"
	"strings"

	"menubar-executor/internal/palette"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"menubar-executor/internal/config"
	"menubar-executor/internal/history"
)

var (
	libHeader       = style.Of(style.Direction(style.Horizontal), style.Padding(0, 18), style.Height(55), style.Align(style.Center), style.Gap(12), style.Background(colMaterial))
	libTitle        = style.Of(style.FontSize(12.5), style.FontWeight(600), style.TextColor(colText))
	libSide         = style.Of(style.Width(240), style.Height(style.Fill), style.Background(colMaterial))
	libSideScroll   = style.Of(style.Padding(12, 10, 10, 10), style.Gap(2))
	libNavRow       = style.Of(style.Direction(style.Horizontal), style.Height(32), style.Padding(0, 9), style.Gap(9), style.Align(style.Center), style.Radius(6), style.Width(style.Fill))
	libNavGroup     = style.Of(style.Direction(style.Horizontal), style.Height(30), style.Padding(0, 8), style.Gap(8), style.Align(style.Center), style.Radius(6), style.Width(style.Fill))
	libNavText      = style.Of(style.FontSize(12.5), style.TextColor(colText))
	libNavIcon      = style.Of(style.FontSize(10), style.Width(14), style.TextColor(colMuted))
	libContent      = style.Of(style.Grow(1), style.Height(style.Fill), style.Background(colMaterial))
	libListCol      = style.Of(style.Width(360), style.Height(style.Fill), style.Background(colSurface))
	libListHead     = style.Of(style.Direction(style.Horizontal), style.Height(48), style.Padding(0, 16), style.Align(style.Center), style.Gap(10))
	libListTitle    = style.Of(style.FontSize(15), style.FontWeight(600), style.TextColor(colText))
	libSmallBtn     = style.Of(style.FontSize(11), style.Height(26), style.Padding(0, 8), style.Radius(6), style.Background(style.Transparent), style.BorderWidth(1), style.BorderColor(colLine), style.TextColor(colMuted))
	libSearchBox    = style.Of(style.Height(38), style.Padding(0, 16, 8, 16))
	libSearchIn     = style.Of(style.Height(34), style.FontSize(13), style.Padding(0, 8), style.PaddingRight(26), style.Radius(8), style.Background(colChrome), style.BorderWidth(0), style.Focused(style.BorderWidth(0)))
	libTags         = style.Of(style.Direction(style.Horizontal), style.Gap(4), style.Align(style.Center))
	libTag          = style.Of(style.FontSize(9.5), style.Padding(1, 5), style.Radius(3), style.Background(colSubtle), style.TextColor(colMuted))
	libTagAuto      = style.Of(style.FontSize(9.5), style.Padding(1, 5), style.Radius(3), style.Background(colSubtle), style.TextColor(colSelectedText))
	libMenuPanel    = style.Of(style.Padding(4), style.Background(colSurface), style.BorderWidth(1), style.BorderColor(colLine), style.Radius(8), style.Width(170))
	libMenuItem     = style.Of(style.Height(26), style.Padding(0, 10), style.Align(style.Center), style.FontSize(12))
	libTagFailure   = style.Of(style.FontSize(9.5), style.Padding(1, 5), style.Radius(3), style.Background(colSubtle), style.TextColor(colFailure))
	libRow          = style.Of(style.Direction(style.Horizontal), style.Height(44), style.Padding(0, 16), style.Gap(10), style.Align(style.Center), style.Radius(0), style.Width(style.Fill))
	libRowSel       = style.Of(libRow, style.Background(colSelection))
	libRowName      = style.Of(style.FontSize(13), style.FontWeight(500), style.TextColor(colText), style.SingleLine(true))
	libRowNameSel   = style.Of(style.FontSize(13), style.FontWeight(500), style.TextColor(colSelectedRow), style.SingleLine(true))
	libInspector    = style.Of(style.Grow(1), style.Height(style.Fill), style.Background(colMaterial))
	libFieldLabel   = style.Of(style.FontSize(10.5), style.FontWeight(500), style.TextColor(colMuted), style.Height(15))
	libInput        = style.Of(style.Height(36), style.FontSize(13), style.Padding(0, 8), style.Radius(7), style.Background(colSurface), style.BorderWidth(1), style.BorderColor(colLine))
	libHint         = style.Of(style.FontSize(10), style.TextColor(colMuted))
	libOptionRow    = style.Of(style.Direction(style.Horizontal), style.Width(style.Fill), style.Height(30), style.Align(style.Center), style.Gap(10))
	libBottomBar    = style.Of(style.Direction(style.Horizontal), style.Height(52), style.Padding(0, 20), style.Align(style.Center), style.Gap(10), style.Background(colChrome))
	libSecondaryBtn = style.Of(style.FontSize(11), style.Height(28), style.Padding(0, 12), style.Radius(6), style.Background(colSubtle), style.TextColor(colText))
	libPrimaryBtn   = style.Of(style.FontSize(11), style.Height(28), style.Padding(0, 12), style.Radius(6), style.Background(colAccent), style.TextColor(style.RGB(255, 255, 255)))
	libSectionCard  = style.Of(style.Background(colSurface), style.Radius(11), style.BorderWidth(1), style.BorderColor(colLine), style.Padding(0, 16))
	libSetRow       = style.Of(style.Direction(style.Horizontal), style.Padding(8, 0), style.Gap(24), style.Align(style.Center), style.Width(style.Fill))
	// 设置页右侧控件的统一宽度。窗口主题把焦点环画在控件内侧（applyInsetFocusRing），
	// 聚焦不改变控件外沿，录制器与下拉在静止和聚焦时右边缘都对齐。
	libSetWidth = style.Of(style.Width(160))
)

// routeForSection / sectionForRoute 是同一份分区映射的两个方向，
// 打开命令库与侧栏切路由都走这里，避免两处 switch 各写一遍。
func routeForSection(section string) string {
	switch section {
	case "history":
		return "history"
	case "settings":
		return "settings"
	}
	return "all"
}

func sectionForRoute(route string) string {
	switch route {
	case "history":
		return "history"
	case "settings":
		return "settings"
	}
	return "commands"
}

// goRoute 切分区，并同步 section 供旧快捷键逻辑使用。
func (su *settingsUI) goRoute(r string) {
	su.route.Set(r)
	section := sectionForRoute(r)
	su.section.Set(section)
	if section == "history" {
		su.refreshHistory()
	}
}

func (su *settingsUI) body() {
	// 窗口主题换成内嵌焦点环的版本，并跟随系统偏好：Watch 的 apply 里写主题是允许的，
	// 直接写在视图体里会被当作“渲染期间写信号”。
	ui.Watch(func() ui.Preferences { return ui.Current().Preferences() }, func(p, _ ui.Preferences) {
		applyInsetFocusRing(ui.Current(), p)
	})
	su.shortcuts()
	ui.Column().Style(style.Of(style.Width(style.Fill), style.Height(style.Fill), style.Background(colSurface))).Children(func() {
		su.headerBar()
		ui.Row().Style(style.Of(style.Direction(style.Horizontal), style.Grow(1), style.Height(0))).Children(func() {
			su.sidebarLib()
			ui.Box().Style(libContent).Children(func() {
				ui.Show(func() bool {
					r := su.route.Get()
					return r != "history" && r != "settings"
				}, func() { su.commandsRoute() })
				ui.Show(func() bool { return su.route.Get() == "history" }, func() { su.historyRoute() })
				ui.Show(func() bool { return su.route.Get() == "settings" }, func() { su.settingsRoute() })
			})
		})
	})
}

// openSheet 用 mygo 原生模态子窗口承载确认/输入：macOS 上它是父窗口的
// sheet（beginSheet:completionHandler:），父窗口在关闭前不接收输入，
// 也不会像 runModal 那样 activateIgnoringOtherApps 抢走应用焦点。
func (su *settingsUI) openSheet(title string, width, height int, build func(close func())) {
	closed := false
	var win *mygo.Window
	close := func() {
		if closed {
			return
		}
		closed = true
		win.Close()
	}
	win = mygo.NewWindow(mygo.WindowOptions{
		Title:         title,
		Parent:        su.win,
		Modal:         true,
		Frameless:     true,
		DisableResize: true,
		DisableMove:   true,
		DisableClose:  true,
		Width:         width,
		Height:        height,
		Content: ui.View(func() {
			ui.Column().Style(style.Of(style.Direction(style.Vertical), style.Gap(10), style.Padding(18, 18, 16, 18), style.Background(colSurface))).Children(func() {
				build(close)
			})
			ui.Shortcut(0, ui.KeyEscape, close)
		}),
	})
	win.Show()
}

// sheetButtons 是 sheet 底部的按钮行样式，与检查器底栏对齐。
func sheetButtons() style.Attr {
	return style.Of(style.Direction(style.Horizontal), style.Gap(8), style.Justify(style.End), style.Padding(4, 0, 0, 0))
}

// newGroupSheet 新建分组：原生 sheet + 原生输入框，写入 groupOrder 并落盘。
func (su *settingsUI) newGroupSheet() {
	name := ui.NewSignal("")
	su.openSheet("新建分组", 340, 148, func(close func()) {
		commit := func() {
			close()
			su.commitGroup(strings.TrimSpace(name.Get()))
		}
		ui.Text("新建分组").Style(style.Of(style.FontSize(14), style.FontWeight(600), style.TextColor(colText)))
		ui.TextInput(name).Placeholder("分组名称").Style(libInput)
		ui.Row().Style(sheetButtons()).Children(func() {
			su.secondaryBtn("取消", close)
			su.primaryBtn("新建", commit)
		})
		ui.Shortcut(0, ui.KeyEnter, commit)
	})
}

func (su *settingsUI) commitGroup(name string) {
	if name == "" {
		return
	}
	for _, g := range su.a.settings.GroupOrder {
		if g == name {
			su.goRoute("group:" + name)
			return
		}
	}
	su.a.settings.GroupOrder = append(su.a.settings.GroupOrder, name)
	if err := su.a.saveSettings(su.a.settings); err != nil {
		su.status.Set("保存失败：" + err.Error())
		return
	}
	su.syncGroups()
	su.status.Set("已新建分组 " + name)
	su.goRoute("group:" + name)
}

func (su *settingsUI) shortcuts() {
	ui.Shortcut(ui.Cmd, ui.KeyS, func() {
		if su.section.Get() == "commands" {
			su.commit()
		}
	})
	ui.Shortcut(ui.Cmd, ui.KeyN, func() {
		if su.section.Get() == "commands" {
			su.addCommand()
		}
	})
	ui.Shortcut(ui.Cmd, ui.KeyO, func() { su.importSettings() })
	ui.Shortcut(ui.Cmd, ui.KeyU, checkForUpdates)
	ui.Shortcut(ui.Cmd, ui.KeyH, func() { su.goRoute("history") })
	// 旧版有应用菜单，⌘Q 系统级可用；新版没有菜单栏，命令库窗口有焦点时补上。
	ui.Shortcut(ui.Cmd, ui.KeyQ, mygo.App.Quit)
	ui.Shortcut(0, ui.KeyEscape, func() {
		if su.section.Get() == "history" || su.section.Get() == "settings" {
			su.goRoute("all")
			return
		}
		su.requestClose()
	})
}

// requestClose 关闭前按需保存；旧版语义：有改动先问。
// 确认框走原生 NSAlert sheet（Parent = 命令库窗口），与旧版
// LibraryWindowController.windowShouldClose 的 runModal 一致。
func (su *settingsUI) requestClose() {
	log.Printf("关闭命令库 dirty=%v", su.dirty())
	if su.dirty() {
		res, err := mygo.Dialog.Message(mygo.MessageOptions{
			Parent:             su.win,
			Type:               mygo.MessageWarning,
			Title:              "放弃未保存的更改？",
			Message:            "当前检查器有未保存的修改。",
			Buttons:            []string{"保存并关闭", "放弃更改", "取消"},
			DefaultButton:      0,
			CancelButton:       2,
			DestructiveButtons: []int{1},
		})
		if err != nil {
			return
		}
		switch res.Button {
		case 0:
			su.commit()
		case 1:
			su.a.loadSettings()
			su.resetCards()
			su.status.Set("已放弃未保存的修改")
		default:
			return
		}
		saveFrame(su.a.libraryPath, su.win.Bounds())
		su.win.Hide()
		return
	}
	saveFrame(su.a.libraryPath, su.win.Bounds())
	su.win.Hide()
}

// mygo 的 Text 放进带背景/固定高度的盒子后按基线排版，不会垂直居中；
// 用 ButtonBase + centeredRow 自组按钮，高度/内边距完全可控。
func (su *settingsUI) baseBtn(label string, h, px, bw float32, bg, fg, border, hover style.Color, fn func()) {
	b := ui.ButtonBase().Style(style.Of(
		style.Direction(style.Horizontal), style.Align(style.Center), style.Justify(style.Center),
		style.NoShrink(true), style.Height(h), style.Padding(0, px), style.Radius(6),
		style.Background(bg), style.BorderWidth(bw), style.BorderColor(border), style.TextColor(fg),
		style.Hover(style.Background(hover)),
	))
	b.Children(func() {
		ui.Text(label).Style(style.Of(style.FontSize(12), style.TextColor(fg), style.NoWrap(true)))
	})
	b.OnClick(fn)
}

func (su *settingsUI) primaryBtn(label string, fn func()) {
	su.baseBtn(label, 26, 12, 0, colAccent, style.RGB(255, 255, 255), style.Transparent, style.RGB(0, 113, 227), fn)
}

func (su *settingsUI) secondaryBtn(label string, fn func()) {
	su.baseBtn(label, 26, 12, 0, colSubtle, colText, style.Transparent, colLine, fn)
}

func (su *settingsUI) smallBtn(label string, fn func()) {
	su.baseBtn(label, 24, 10, 1, style.Transparent, colMuted, colLine, colSubtle, fn)
}

// plainBtn 是检查器底栏/设置页用的无底色文字按钮，与 primaryBtn 同高，保证基线一致。
func (su *settingsUI) plainBtn(label string, fn func()) {
	su.baseBtn(label, 26, 10, 0, style.Transparent, colText, style.Transparent, colSubtle, fn)
}

// playIcon 是检查器底栏「试跑」前的三角图标，对齐 site 的 PLAY_SVG。
var playIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor"><path d="M7 4v16l13-8z"/></svg>`))

// hiddenEyeIcon 是侧栏分组行右侧的隐藏标记，对齐 site 的 EYE_OFF_SVG（划线眼睛）。
var hiddenEyeIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M10.733 5.076a10.744 10.744 0 0 1 11.205 6.575 1 1 0 0 1 0 .696 10.747 10.747 0 0 1-1.444 2.49"/><path d="M14.084 14.158a3 3 0 0 1-4.242-4.242"/><path d="M17.479 17.499a10.75 10.75 0 0 1-15.417-5.151 1 1 0 0 1 0-.696 10.75 10.75 0 0 1 4.446-5.143"/><path d="m2 2 20 20"/></svg>`))

// runBtn 是底栏唯一的带框按钮「试跑」：直接用 mygo 原生 Button，底色/边框/hover/
// 焦点环都走原生实现（对应 site 的 .foot-btn）。高度写死 26，才能和旁边的
// plainBtn、primaryBtn 对齐在同一条基线上。
func (su *settingsUI) runBtn(label string, fn func()) {
	b := ui.Button("").Label(label).Style(style.Of(
		style.Direction(style.Horizontal), style.Gap(5), style.NoShrink(true),
		style.Height(26), style.Padding(0, 10), style.Radius(6),
		style.Background(colSurface), style.BorderWidth(1), style.BorderColor(colLine),
		style.TextColor(colText),
		style.Hover(style.Background(colSubtle), style.BorderColor(colLine)),
		style.Pressed(style.Background(colSubtle)),
	))
	b.Children(func() {
		ui.Icon(playIcon).Style(style.Of(style.FontSize(9), style.TextColor(colText)))
		ui.Text(label).Style(style.Of(style.FontSize(12), style.TextColor(colText), style.NoWrap(true)))
	})
	b.OnClick(fn)
}

// dirtyBadge 显示「未保存」，避免编辑后忘记点保存。
func (su *settingsUI) dirtyBadge() {
	ui.Show(su.dirty, func() {
		ui.Row().Style(style.Of(style.Direction(style.Horizontal), style.Gap(5), style.Align(style.Center))).Children(func() {
			ui.Box().Style(style.Of(style.Width(6), style.Height(6), style.Radius(3), style.Background(colAccent)))
			ui.Text("未保存").Style(style.Of(style.FontSize(10.5), style.FontWeight(500), style.TextColor(colAccent)))
		})
	})
}

func (su *settingsUI) headerBar() {
	ui.Row().Style(libHeader).DragWindow().Children(func() {
		ui.Row().Style(style.Of(style.Direction(style.Horizontal), style.Gap(8), style.Align(style.Center))).Children(func() {
			trafficDot(style.RGB(255, 95, 87), "×", func() { su.requestClose() })
			trafficDot(style.RGB(254, 188, 46), "−", func() { su.win.Minimize() })
			trafficDot(style.RGB(40, 200, 64), "＋", func() { su.win.ToggleMaximize() })
		})
		ui.Text("MenuBarExecutor").Style(style.Of(libTitle, style.Padding(0, 0, 0, 0)))
		su.dirtyBadge()
		ui.Text(func() string { return su.status.Get() }).Style(style.Of(style.FontSize(11), style.TextColor(colMuted), style.Grow(1)))
	})
}

// trafficDot 自绘红绿灯：隐藏原生按钮后由视图负责关闭/最小化/缩放。
// 符号用线条绘制（Text 的基线居中会偏移），尺寸按 macOS 12pt 圆点。
func trafficDot(color style.Color, glyph string, action func()) {
	h := ui.NewSignal(false)
	var el ui.Element
	el = ui.Box().Style(style.Of(style.Width(12), style.Height(12), style.Radius(6), style.Background(color))).
		OnHover(func(in bool) { h.Set(in) }).
		OnClick(action).
		Draw(func(p *ui.Painter, r ui.Rect) {
			if !h.Peek() {
				return
			}
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			ink := style.RGB(70, 45, 30)
			seg := func(x0, y0, x1, y1 float32) {
				p.StrokePolyline([][2]float32{{x0, y0}, {x1, y1}}, 1.0, ink)
			}
			switch glyph {
			case "×":
				seg(cx-2.4, cy-2.4, cx+2.4, cy+2.4)
				seg(cx-2.4, cy+2.4, cx+2.4, cy-2.4)
			case "−":
				seg(cx-3, cy, cx+3, cy)
			case "＋":
				seg(cx-3, cy, cx+3, cy)
				seg(cx, cy-3, cx, cy+3)
			}
		})
	ui.Effect(func() {
		h.Get()
		el.Repaint()
	})
}

func (su *settingsUI) sidebarLib() {
	rowBg := func(active func() bool, hover *ui.Signal[bool]) style.Attr {
		return style.Dynamic(func() style.Attr {
			switch {
			case active():
				return style.Of(style.Background(colSideSel))
			case hover.Get():
				return style.Of(style.Background(colSideHover))
			}
			return style.Of()
		})
	}
	nav := func(key, icon, label string) {
		h := ui.NewSignal(false)
		active := func() bool { return su.route.Get() == key }
		ui.Row().Style(libNavRow, rowBg(active, h)).
			OnHover(func(in bool) { h.Set(in) }).
			OnClick(func() { su.goRoute(key) }).
			Children(func() {
				ui.Text(icon).Style(libNavIcon)
				ui.Text(label).Style(style.Dynamic(func() style.Attr {
					if active() {
						return style.Of(libNavText, style.TextColor(colSelectedRow))
					}
					return libNavText
				}))
			})
	}

	ui.Column().Style(libSide).Children(func() {
		ui.ScrollView().Style(style.Of(style.Grow(1), style.Height(0))).Children(func() {
			ui.Column().Style(libSideScroll).Children(func() {
				nav("all", "›_", "全部命令")

				ui.Row().Style(style.Of(style.Direction(style.Horizontal), style.Padding(18, 9, 6, 9), style.Align(style.Center), style.Gap(6))).Children(func() {
					ui.Text("分组").Style(style.Of(style.FontSize(11.5), style.FontWeight(600), style.TextColor(colMuted), style.Grow(1)))
					ui.Box().Style(style.Of(style.Width(18), style.Height(18), style.Align(style.Center), style.Justify(style.Center))).OnClick(func() {
						su.newGroupSheet()
					}).Children(func() {
						ui.Text("+").Style(style.Of(style.FontSize(13), style.TextColor(colMuted)))
					})
				})
				ui.For(su.groups, func(name string) string { return name }, func(name string) {
					h := ui.NewSignal(false)
					menuOpen := ui.NewSignal(false)
					active := func() bool { return su.route.Get() == "group:"+name }
					vis := su.groupVisible[name]
					row := ui.Row().Style(libNavGroup, rowBg(active, h)).
						OnHover(func(in bool) { h.Set(in) }).
						OnClick(func() { su.goRoute("group:" + name) }).
						Drag("g:" + name).
						OnDrop(func(v string, _ ui.Point) {
							switch {
							case strings.HasPrefix(v, "g:"):
								su.moveGroupBefore(strings.TrimPrefix(v, "g:"), name)
							case strings.HasPrefix(v, "c:"):
								su.moveCommandToGroup(strings.TrimPrefix(v, "c:"), name)
							}
						}).
						Children(func() {
							ui.Text(name).Style(style.Dynamic(func() style.Attr {
								switch {
								case active():
									return style.Of(style.FontSize(12.5), style.TextColor(colSelectedRow))
								case vis != nil && !vis.Get():
									return style.Of(style.FontSize(12.5), style.TextColor(colMuted))
								}
								return style.Of(style.FontSize(12.5), style.TextColor(colText))
							}))
							ui.Text("").Style(style.Of(style.Grow(1)))
							ui.Show(func() bool { return vis != nil && !vis.Get() }, func() {
								ui.Icon(hiddenEyeIcon).Style(style.Of(style.FontSize(11), style.TextColor(colMuted)))
							})
						})
					m := ui.ContextMenuBase(row, menuOpen)
					m.Popup(func(panel ui.Element) {
						panel.Style(libMenuPanel)
						item := func(label string, fn func()) {
							m.Item().Style(libMenuItem).Children(func() { ui.Text(label) }).OnClick(fn)
						}
						item("重命名分组…", func() {
							su.renameGroupSheet(name)
						})
						hidden := vis != nil && !vis.Peek()
						if hidden {
							item("显示分组", func() { su.setGroupVisible(name, true) })
						} else {
							item("隐藏分组", func() { su.setGroupVisible(name, false) })
						}
						m.Separator()
						item("上移", func() { su.moveGroup(name, -1) })
						item("下移", func() { su.moveGroup(name, 1) })
						m.Separator()
						item("删除分组", func() { su.deleteGroup(name) })
					})
				})
				ui.Show(func() bool { return len(su.groups.Get()) > 0 }, func() {
					vis := su.ungroupedVisible
					h := ui.NewSignal(false)
					active := func() bool { return su.route.Get() == "ungrouped" }
					ui.Row().Style(libNavGroup, rowBg(active, h)).
						OnHover(func(in bool) { h.Set(in) }).
						OnClick(func() { su.goRoute("ungrouped") }).
						OnDrop(func(v string, _ ui.Point) {
							if strings.HasPrefix(v, "c:") {
								su.moveCommandToGroup(strings.TrimPrefix(v, "c:"), "")
							}
						}).
						Children(func() {
							ui.Text("未分组").Style(style.Dynamic(func() style.Attr {
								if active() {
									return style.Of(style.FontSize(12.5), style.TextColor(colSelectedRow))
								}
								if !vis.Get() {
									return style.Of(style.FontSize(12.5), style.TextColor(colMuted))
								}
								return style.Of(style.FontSize(12.5), style.TextColor(colText))
							}))
						})
				})
			})
		})
		ui.Column().Style(style.Of(style.Padding(12, 10, 10, 10), style.Gap(2))).Children(func() {
			nav("history", "◷", "执行历史")
			nav("settings", "☰", "设置")
		})
	})
}

// listScope 把当前路由翻成搜索范围：scope 是范围名，scoped 表示范围比「全部命令」窄。
func (su *settingsUI) listScope() (scope string, scoped bool) {
	switch route := su.route.Get(); {
	case strings.HasPrefix(route, "group:"):
		return strings.TrimPrefix(route, "group:"), true
	case route == "ungrouped":
		return "未分组", true
	}
	return "全部命令", false
}

func (su *settingsUI) visibleCards() []*commandCard {
	q := strings.ToLower(strings.TrimSpace(su.listQ.Get()))
	route := su.route.Get()
	scope, scoped := su.listScope()
	cards := su.cardsSig.Get()
	out := make([]*commandCard, 0, len(cards))
	for _, c := range cards {
		g := strings.TrimSpace(c.group.Get())
		// 搜索跟着当前路由走：全部命令=在全部命令里搜，分组=只在这个分组里搜，
		// 未分组=只在未分组的命令里搜。在分组里搜出别的分组的命令，容易改错对象。
		if scoped {
			if strings.HasPrefix(route, "group:") && g != scope {
				continue
			}
			if route == "ungrouped" && g != "" {
				continue
			}
		}
		if q != "" &&
			!strings.Contains(strings.ToLower(c.name.Get()), q) &&
			!strings.Contains(strings.ToLower(c.command.Get()), q) &&
			!(scoped == false && strings.Contains(strings.ToLower(g), q)) {
			continue
		}
		out = append(out, c)
	}
	return out
}

func (su *settingsUI) listTitle() string {
	scope, scoped := su.listScope()
	switch {
	case su.listQ.Get() != "" && scoped:
		return "「" + scope + "」搜索结果"
	case su.listQ.Get() != "":
		return "搜索结果"
	}
	return scope
}

// listPlaceholder 让搜索框自己说明搜哪一层，避免以为还在搜全部命令。
func (su *settingsUI) listPlaceholder() string {
	scope, scoped := su.listScope()
	if !scoped {
		return "搜索全部命令"
	}
	return "在「" + scope + "」中搜索"
}

func (su *settingsUI) commandsRoute() {
	ui.Row().Style(style.Of(style.Direction(style.Horizontal), style.Width(style.Fill), style.Height(style.Fill))).Children(func() {
		ui.Column().Style(style.Of(libListCol, style.BorderColor(colLine), style.BorderWidth(0, 0, 0, 1))).Children(func() {
			ui.Row().Style(libListHead).Children(func() {
				ui.Text(func() string { return su.listTitle() }).Style(libListTitle)
				ui.Text("").Style(style.Of(style.Grow(1)))
				su.smallBtn("＋", func() { su.addCommand() })
			})
			ui.Row().Style(libSearchBox).Children(func() {
				t := ui.TextInput(su.listQ).Placeholder(func() string { return su.listPlaceholder() }).Style(style.Of(libSearchIn, style.Width(style.Fill)))
				t.Label("搜索命令")
				t.Children(func() { searchClear(su.listQ) })
			})
			ui.Box().Style(style.Of(style.Grow(1), style.Height(0))).Children(func() {
				cards := ui.NewMemoFunc(func() []*commandCard { return su.visibleCards() }, func(a, b []*commandCard) bool {
					if len(a) != len(b) {
						return false
					}
					for i := range a {
						if a[i] != b[i] {
							return false
						}
					}
					return true
				})
				ui.List(cards, func(c *commandCard) string { return c.id }, func(c *commandCard, r ui.ListRow) {
					su.listRow(c, r)
				}).Select(su.selCmd).
					KeepAccent().
					RowStyle(style.Of(style.Padding(0))).
					OnActivate(func(c *commandCard) {
						su.selCmd.Set(c.id)
					}).
					Style(style.Of(style.Grow(1), style.Background(style.Transparent)))
				ui.Show(func() bool { return len(cards.Get()) == 0 }, func() {
					ui.Column().Style(style.Of(style.Grow(1), style.Align(style.Center), style.Direction(style.Vertical), style.Gap(8), style.Padding(24))).Children(func() {
						ui.Text("没有命令").Style(style.Of(style.FontSize(13), style.FontWeight(500), style.TextColor(colText)))
						ui.Text("添加一条命令，或清空搜索。").Style(style.Of(style.FontSize(11), style.TextColor(colMuted)))
						su.smallBtn("添加命令", func() { su.addCommand() })
					})
				})
			})
		})
		ui.Divider()
		ui.Box().Style(libInspector).Children(func() {
			su.inspector()
		})
	})
}

func (su *settingsUI) listRow(c *commandCard, r ui.ListRow) {
	selected := func() bool { return r.Selected() }
	h := ui.NewSignal(false)
	ui.Row().Style(style.Dynamic(func() style.Attr {
		switch {
		case selected():
			return libRowSel
		case h.Get():
			return style.Of(libRow, style.Background(colSubtle))
		}
		return libRow
	})).
		OnHover(func(in bool) { h.Set(in) }).
		OnClick(func() { su.selCmd.Set(c.id) }).
		Drag("c:" + c.id).
		Children(func() {
			ui.Text(func() string { return c.name.Get() }).Style(style.Dynamic(func() style.Attr {
				if selected() {
					return libRowNameSel
				}
				return libRowName
			})).Style(style.Of(style.Grow(1)))
			ui.Row().Style(libTags).Children(func() {
				ui.Show(c.direct, func() { ui.Text("直接").Style(libTag) })
				ui.Show(c.auto, func() { ui.Text("自动").Style(libTagAuto) })
				ui.Show(c.hidden, func() { ui.Text("已隐藏").Style(libTag) })
			})
		})
}

func (su *settingsUI) inspector() {
	ui.For(su.cardsSig, func(c *commandCard) string { return c.id }, func(c *commandCard) {
		ui.Show(func() bool { return su.selCmd.Get() == c.id }, func() { su.inspectorFor(c) })
	})
	ui.Show(func() bool {
		cards := su.cardsSig.Get()
		return len(cards) == 0 || indexOfCommand(cards, su.selCmd.Get()) < 0
	}, func() {
		ui.Column().Style(style.Of(style.Grow(1), style.Align(style.Center), style.Direction(style.Vertical), style.Gap(8), style.Padding(24))).Children(func() {
			ui.Text("选择一条命令").Style(style.Of(style.FontSize(13), style.FontWeight(500), style.TextColor(colText)))
			ui.Text("从左边的列表选择命令，或新建一条。").Style(style.Of(style.FontSize(11), style.TextColor(colMuted)))
			su.smallBtn("添加命令", func() { su.addCommand() })
		})
	})
}

func (su *settingsUI) inspectorFor(c *commandCard) {
	ui.Column().Style(style.Of(style.Height(style.Fill), style.Width(style.Fill))).Children(func() {
		ui.Column().Style(style.Of(style.Grow(1), style.Height(0), style.Padding(16, 22), style.Gap(0))).Children(func() {
			func() {
				field := func(label string) {
					ui.Text(label).Style(style.Of(libFieldLabel, style.MarginBottom(5)))
				}
				field("命令名称")
				ui.TextInput(c.name).Placeholder("例如：启动 Docker 服务").Style(style.Of(libInput, style.Width(style.Fill)))
				ui.Text("").Style(style.Of(style.Height(12)))
				field("命令内容")
				// TextArea 的多行文本从内容盒顶部开始排，libInput 的 Padding(0,8)
				// 只给左右留白，看起来会贴住上边框；这里给上下各 8pt 内边距。
				ui.TextArea(c.command).Style(style.Of(libInput, style.Padding(8, 8), style.Height(86), style.FontSize(13), style.Font("monospace"), style.Width(style.Fill)))
				ui.Text("").Style(style.Of(style.Height(12)))
				ui.Row().Style(style.Of(style.Direction(style.Horizontal), style.Gap(12))).Children(func() {
					ui.Column().Style(style.Of(style.Width(170))).Children(func() {
						field("分组")
						ui.TextInput(c.group).Placeholder("选择或输入分组").Style(style.Of(libInput, style.Width(style.Fill)))
					})
					ui.Column().Style(style.Of(style.Grow(1))).Children(func() {
						field("工作目录（可空）")
						ui.TextInput(c.dir).Placeholder("~ 或绝对路径").Style(style.Of(libInput, style.Width(style.Fill)))
					})
				})
				ui.Text("支持 ~，留空使用默认目录。").Style(style.Of(libHint, style.Padding(4, 0)))
				ui.Text("").Style(style.Of(style.Height(8)))
				su.optionRow(c.auto, "打开面板时自动执行", "每次打开都会运行")
				su.optionRow(c.direct, "直接执行", "跳过 ~/.zshrc")
				su.optionRow(c.notify, "手动执行完成后通知", "")
				su.optionRow(c.hidden, "在命令面板中隐藏", "自动执行同时暂停")
				ui.Show(func() bool { return c.auto.Get() && c.hidden.Get() }, func() {
					ui.Row().Style(style.Of(style.Direction(style.Horizontal), style.Padding(8, 10), style.Gap(8), style.Radius(7), style.Background(colSubtle), style.BorderWidth(1), style.BorderColor(colLine), style.MarginTop(8))).Children(func() {
						ui.Text("◑").Style(style.Of(style.FontSize(10), style.TextColor(colMuted)))
						ui.Text("命令已隐藏，打开面板时不会自动执行。").Style(style.Of(style.FontSize(11), style.TextColor(colMuted)))
					})
				})
				ui.Text(func() string {
					if c.auto.Get() {
						return "自动执行每次打开都会运行，不计入历史、不通知。"
					}
					return "命令超过 30 秒会终止。"
				}).Style(style.Of(libHint, style.Padding(8, 0)))
			}()
		})
		ui.Row().Style(libBottomBar).Children(func() {
			su.runBtn("试跑", func() { su.dryRun(c) })
			su.plainBtn("删除", func() {
				if i := indexOfCommand(su.cards, c.id); i >= 0 {
					su.deleteCard(i)
				}
			})
			ui.Text("").Style(style.Of(style.Grow(1)))
			su.dirtyBadge()
			su.plainBtn("撤销", func() {
				// 撤销本次全部未保存修改（含新增、删除）：只回填卡片信号，不重建窗口。
				su.a.loadSettings()
				if su.restoreCards() {
					su.status.Set("已撤销；原命令已不存在，已切到相邻命令")
				} else {
					su.status.Set("已撤销到上次保存的状态")
				}
			})
			su.primaryBtn("保存更改", func() { su.commit() })
		})
	})
}

func (su *settingsUI) optionRow(sig *ui.Signal[bool], label, hint string) {
	// 整行可点：旧版 SwiftUI Toggle 允许点标签切换；mygo 的 Switch 命中区只有
	// 36×20 的轨道，实测点击容易落空，所以自绘胶囊并把切换挂在整行上。
	var pill ui.Element
	draw := func(p *ui.Painter, r ui.Rect) {
		track := colSwitchOff
		if sig.Peek() {
			track = colAccent
		}
		p.Fill(r, track, r.H/2)
		knob := float32(16)
		x := r.X + 2
		if sig.Peek() {
			x = r.X + r.W - knob - 2
		}
		p.Fill(ui.Rect{X: x, Y: r.Y + (r.H-knob)/2, W: knob, H: knob}, colWhite, knob/2)
	}
	ui.Row().Style(libOptionRow).OnClick(func() {
		sig.Set(!sig.Peek())
	}).Children(func() {
		pill = ui.Box().Style(style.Of(style.Width(36), style.Height(20), style.NoShrink(true)))
		pill = pill.Draw(draw)
		ui.Row().Style(style.Of(style.Direction(style.Horizontal), style.Align(style.Center), style.Gap(6))).Children(func() {
			ui.Text(label).Style(style.Of(style.FontSize(11.5), style.TextColor(colText)))
			if hint != "" {
				ui.Text(hint).Style(style.Of(style.FontSize(10), style.TextColor(colMuted)))
			}
		})
	})
	ui.Effect(func() {
		sig.Get()
		pill.Repaint()
	})
}

func (su *settingsUI) settingsRoute() {
	ui.Column().Style(style.Of(style.Grow(1), style.Height(style.Fill), style.Background(colSubtle))).Children(func() {
		ui.Row().Style(style.Of(style.Direction(style.Horizontal), style.Padding(18, 26, 10, 26), style.Align(style.Center), style.Gap(10))).Children(func() {
			ui.Text("设置").Style(style.Of(style.FontSize(20), style.FontWeight(600), style.TextColor(colText)))
			ui.Text("").Style(style.Of(style.Grow(1)))
			ui.Text(currentVersion()).Style(style.Of(style.FontSize(9.5), style.TextColor(colMuted)))
		})
		ui.ScrollView().Style(style.Of(style.Grow(1), style.Height(0))).Children(func() {
			ui.Column().Style(style.Of(style.Padding(18, 30), style.Gap(14))).Children(func() {
				su.setSection("呼出与输入", func() {
					su.setRow("全局快捷键", "呼出面板", func() {
						ui.ShortcutRecorder(su.shortcutKey).
							OnRecording(func(recording bool) {
								if recording {
									su.a.suspendShortcut()
									return
								}
								acc := su.shortcutKey.Peek().Accelerator()
								if err := su.a.applyShortcut(acc); err != nil {
									su.status.Set(err.Error())
									su.shortcutKey.Set(parseAccelerator(su.a.shortcut))
									return
								}
								su.status.Set("快捷键: " + shortcutLabel(acc))
							}).
							Style(libSetWidth)
					})
					su.setRow("面板输入法", "打开面板时切换", func() {
						ui.Select(su.inputSource, su.inputNames).Style(libSetWidth).OnChange(func() { su.prefsChanged() })
					})
				})
				su.setSection("启动、通知与更新", func() {
					su.setRow("登录时启动", "使用系统登录项", func() {
						ui.Switch(su.launchAtLogin, "").OnChange(func() { su.prefsChanged() })
					})
					su.setRow("系统通知", "失败时发送", func() {
						su.plainBtn("打开系统设置 ↗", func() {
							_ = mygo.Shell.OpenExternal("x-apple.systempreferences:com.apple.Notifications-Settings.extension")
						})
					})
					su.setRow("自动检查更新", "每天一次", func() {
						ui.Switch(su.autoCheck, "").OnChange(func() { su.setAutoCheckPref() })
					})
					su.setRow("自动下载更新", "后台发现新版就装，重启生效", func() {
						ui.Switch(su.autoDownload, "").OnChange(func() { su.setAutoDownloadPref() })
					})
					su.setRow("检查更新", "打开更新窗口", func() {
						su.plainBtn("检查更新…", checkForUpdates)
					})
				})
				su.setSection("配置文件", func() {
					su.setRow("备份与恢复", "导出 / 导入 settings.json", func() {
						ui.Row().Style(style.Of(style.Direction(style.Horizontal), style.Gap(8))).Children(func() {
							su.plainBtn("导出", func() { su.exportSettings() })
							su.plainBtn("导入…", func() { su.importSettings() })
						})
					})
					su.setRow("配置路径", "", func() {
						ui.Row().Style(style.Of(style.Direction(style.Horizontal), style.Gap(8), style.Align(style.Center))).Children(func() {
							ui.Text(su.a.settingsPath).Style(style.Of(style.FontSize(12), style.Font("monospace"), style.TextColor(colMuted), style.SingleLine(true), style.Width(380)))
							su.plainBtn("在 Finder 中显示", func() { _ = mygo.Shell.OpenPath(filepath.Dir(su.a.settingsPath)) })
						})
					})
					su.setRow("退出应用", "", func() {
						su.plainBtn("退出", mygo.App.Quit)
					})
				})
			})
		})
	})
}

func (su *settingsUI) setSection(title string, body func()) {
	ui.Text(title).Style(style.Of(style.FontSize(12), style.FontWeight(500), style.TextColor(colMuted), style.Padding(0, 0, 0, 4)))
	ui.Column().Style(libSectionCard).Children(body)
}

func (su *settingsUI) setRow(title, hint string, control func()) {
	ui.Row().Style(libSetRow).Children(func() {
		ui.Column().Style(style.Of(style.Grow(1), style.Gap(2))).Children(func() {
			ui.Text(title).Style(style.Of(style.FontSize(13), style.TextColor(colText)))
			if hint != "" {
				ui.Text(hint).Style(style.Of(style.FontSize(12), style.TextColor(colMuted)))
			}
		})
		control()
	})
	ui.Divider()
}

func (su *settingsUI) historyRoute() {
	recs := su.records.Get()
	hint := "最近 100 条 · 自动执行不计入"
	clear := func() {
		res, err := mygo.Dialog.Message(mygo.MessageOptions{
			Parent:             su.win,
			Type:               mygo.MessageWarning,
			Title:              "确认清空",
			Message:            "确定要清空所有执行记录吗？",
			Buttons:            []string{"清空", "取消"},
			DefaultButton:      0,
			CancelButton:       1,
			DestructiveButtons: []int{0},
		})
		if err != nil || res.Button != 0 {
			return
		}
		su.a.history.Clear()
		su.refreshHistory()
	}
	ui.Row().Style(style.Of(style.Direction(style.Horizontal), style.Width(style.Fill), style.Height(style.Fill), style.Gap(3))).Children(func() {
		// 与命令库保持一致的三栏：列表列（标题/列头/行） + 1px 竖线 + 详情列。
		ui.Column().Style(style.Of(libListCol, style.BorderColor(colLine), style.BorderWidth(0, 1, 0, 0))).Children(func() {
			ui.Row().Style(libListHead).Children(func() {
				ui.Column().Style(style.Of(style.Gap(2))).Children(func() {
					ui.Text("执行历史").Style(libListTitle)
					ui.Text(func() string { return hint }).Style(style.Of(style.FontSize(10), style.TextColor(colMuted)))
				})
				ui.Text("").Style(style.Of(style.Grow(1)))
				su.smallBtn("清空", clear)
			})
			ui.Column().Style(style.Of(style.Gap(0), style.Padding(9, 16, 4, 16))).Children(func() {
				ui.Row().Style(style.Of(style.Direction(style.Horizontal), style.Height(20), style.Align(style.Center))).Children(func() {
					ui.Text("命令").Style(style.Of(style.FontSize(9.5), style.FontWeight(600), style.TextColor(colMuted), style.Grow(1)))
					ui.Text("时间").Style(style.Of(style.FontSize(9.5), style.FontWeight(600), style.TextColor(colMuted)))
				})
			})
			ui.Box().Style(style.Of(style.Grow(1), style.Height(0))).Children(func() {
				items := ui.NewMemoFunc(func() []history.Record { return recs }, recordsEqual)
				ui.List(items, func(r history.Record) string { return r.ID }, func(r history.Record, row ui.ListRow) {
					su.histRow(r, row)
				}).Select(su.histSel).
					KeepAccent().
					RowStyle(style.Of(style.Padding(0))).
					OnActivate(func(r history.Record) { su.histSel.Set(r.ID) }).
					Style(style.Of(style.Grow(1)))
				ui.Show(func() bool { return len(recs) == 0 }, func() {
					ui.Text("暂无执行记录。").Style(style.Of(style.FontSize(12), style.TextColor(colMuted), style.Padding(16)))
				})
			})
		})
		ui.Box().Style(libInspector).Children(func() {
			su.histDetail()
		})
	})
}

func (su *settingsUI) histRow(r history.Record, row ui.ListRow) {
	h := ui.NewSignal(false)
	ui.Row().Style(style.Dynamic(func() style.Attr {
		switch {
		case row.Selected():
			return libRowSel
		case h.Get():
			return style.Of(libRow, style.Background(colSubtle))
		}
		return libRow
	})).
		OnHover(func(in bool) { h.Set(in) }).
		OnClick(func() { su.histSel.Set(r.ID) }).
		Children(func() {
			ui.Text(r.CommandName).Style(style.Dynamic(func() style.Attr {
				if row.Selected() {
					return libRowNameSel
				}
				return libRowName
			})).Style(style.Of(style.Grow(1)))
			ui.Row().Style(libTags).Children(func() {
				if !r.Success {
					ui.Text("失败").Style(libTagFailure)
				}
			})
			ui.Text(formatExecutedAt(r.ExecutedAt)).Style(style.Of(style.FontSize(10), style.Font("monospace"), style.TextColor(colMuted)))
		})
}

func (su *settingsUI) histDetail() {
	ui.Show(func() bool {
		var found bool
		for _, r := range su.records.Get() {
			if r.ID == su.histSel.Get() {
				found = true
				break
			}
		}
		return !found
	}, func() {
		ui.Column().Style(style.Of(style.Grow(1), style.Align(style.Center), style.Direction(style.Vertical), style.Gap(8), style.Padding(24))).Children(func() {
			ui.Text("执行之后，记录会显示在这里").Style(style.Of(style.FontSize(13), style.FontWeight(500), style.TextColor(colText)))
			ui.Text("手动执行的命令会记录时间、原文、成败与输出。").Style(style.Of(style.FontSize(11), style.TextColor(colMuted)))
		})
	})
	for _, rec := range su.records.Get() {
		rec := rec
		ui.Show(func() bool { return su.histSel.Get() == rec.ID }, func() {
			su.histDetailFor(rec)
		})
	}
}

func (su *settingsUI) histDetailFor(rec history.Record) {
	status := "成功"
	sc := colSuccess
	if !rec.Success {
		status = "失败"
		sc = colFailure
	}
	block := style.Of(style.FontSize(11), style.Font("monospace"), style.Padding(11), style.Background(colSubtle), style.BorderWidth(1), style.BorderColor(colLine), style.Radius(7), style.Width(style.Fill))
	ui.ScrollView().Style(style.Of(style.Grow(1), style.Height(0))).Children(func() {
		ui.Column().Style(style.Of(style.Padding(22), style.Gap(6))).Children(func() {
			ui.Text(rec.CommandName).Style(style.Of(style.FontSize(19), style.FontWeight(600), style.TextColor(colText)))
			ui.Row().Style(style.Of(style.Direction(style.Horizontal), style.Gap(8), style.Align(style.Center))).Children(func() {
				ui.Text(status).Style(style.Of(style.FontSize(10.5), style.TextColor(sc)))
				ui.Text(formatExecutedAt(rec.ExecutedAt) + " · 手动执行").Style(style.Of(style.FontSize(10.5), style.TextColor(colMuted)))
				ui.Text("").Style(style.Of(style.Grow(1)))
				if id, ok := su.findCommandForRecord(rec); ok {
					su.plainBtn("查看命令", func() { su.revealCommand(id) })
				}
				su.primaryBtn("重新执行", func() {
					su.a.execute(commandForRecord(rec))
				})
			})
			ui.Text("命令").Style(style.Of(style.FontSize(10), style.FontWeight(600), style.TextColor(colMuted), style.Padding(18, 0, 7, 0)))
			ui.Text(rec.CommandText).Style(block)
			if strings.TrimSpace(rec.Failure) != "" {
				ui.Text("失败原因").Style(style.Of(style.FontSize(10), style.FontWeight(600), style.TextColor(colMuted), style.Padding(18, 0, 7, 0)))
				ui.Text(rec.Failure).Style(style.Of(block, style.TextColor(colFailure)))
			}
			ui.Text("输出").Style(style.Of(style.FontSize(10), style.FontWeight(600), style.TextColor(colMuted), style.Padding(18, 0, 7, 0)))
			if strings.TrimSpace(rec.Output) == "" {
				ui.Text("（无输出）").Style(style.Of(block, style.TextColor(colMuted)))
			} else {
				ui.Text(rec.Output).Style(style.Of(block, style.Height(260)))
			}
			ui.Text("每条记录最多保存 500 字符输出。").Style(style.Of(style.FontSize(9.5), style.TextColor(colMuted)))
		})
	})
}

// commandForRecord 用历史记录重建执行用的 Command。
// 必须带上执行时的工作目录与「直接执行」标记：旧版记录里没有这两项，
// 缺失时按空目录 / 走交互式 shell 处理，与旧版行为一致；带上它们才能保证
// 从历史重跑的命令和第一次执行走同一条路径、同一个 cwd。
func commandForRecord(rec history.Record) *config.Command {
	cmd := &config.Command{
		ID:              rec.ID,
		Name:            rec.CommandName,
		Command:         rec.CommandText,
		DirectExecution: rec.DirectExecution,
	}
	if dir := strings.TrimSpace(rec.WorkingDirectory); dir != "" {
		cmd.WorkingDirectory = &dir
	}
	return cmd
}

// findCommandForRecord 历史记录只存名称/原文，按两者精确匹配找回命令。
func (su *settingsUI) findCommandForRecord(rec history.Record) (string, bool) {
	for _, c := range su.a.settings.Commands {
		if c.Name == rec.CommandName && c.Command == rec.CommandText {
			return c.ID, true
		}
	}
	return "", false
}

// revealCommand 从历史详情跳到命令库并选中对应命令（旧版「来源」跳转）。
func (su *settingsUI) revealCommand(id string) {
	su.goRoute("all")
	if indexOfCommand(su.cards, id) >= 0 {
		su.selectCommand(id)
	}
}

// indexOfCommand 按命令 ID 找卡片下标，供重建后保持选中。
func indexOfCommand(cards []*commandCard, id string) int {
	if id == "" {
		return -1
	}
	for i, c := range cards {
		if c.id == id {
			return i
		}
	}
	return -1
}

// resetCards 用已保存配置回填卡片，保留窗口与选中。
func (su *settingsUI) resetCards() {
	su.pending = false
	su.build()
}

// restoreCards 还原到已保存配置，并尽量留在第三栏。
// 被还原掉的多是新增或副本命令，原 ID 不再存在；此时按原位置选择相邻命令，
// 避免右侧编辑栏退回“选择一条命令”的空状态。
func (su *settingsUI) restoreCards() bool {
	prevID := su.selCmd.Peek()
	prevIndex := -1
	for i, c := range su.cards {
		if c.id == prevID {
			prevIndex = i
			break
		}
	}
	su.pending = false
	su.build()
	if prevID == "" || indexOfCommand(su.cards, prevID) >= 0 {
		return false
	}
	if len(su.cards) == 0 {
		return false
	}
	idx := prevIndex
	if idx < 0 {
		idx = 0
	}
	if idx >= len(su.cards) {
		idx = len(su.cards) - 1
	}
	su.selCmd.Set(su.cards[idx].id)
	return true
}

// selectCommand 选中命令；列表按 ID 记录选中，无需再同步下标。
func (su *settingsUI) selectCommand(id string) {
	su.selCmd.Set(id)
}

// renameGroupSheet 分组重命名：原生 sheet + 原生输入框，预填当前名称。
func (su *settingsUI) renameGroupSheet(oldName string) {
	name := ui.NewSignal(oldName)
	su.openSheet("重命名分组", 340, 148, func(close func()) {
		commit := func() {
			close()
			su.renameGroup(oldName, strings.TrimSpace(name.Get()))
		}
		ui.Text("重命名分组").Style(style.Of(style.FontSize(14), style.FontWeight(600), style.TextColor(colText)))
		ui.TextInput(name).Placeholder("分组名称").Style(libInput)
		ui.Row().Style(sheetButtons()).Children(func() {
			su.secondaryBtn("取消", close)
			su.primaryBtn("保存", commit)
		})
		ui.Shortcut(0, ui.KeyEnter, commit)
	})
}

func (su *settingsUI) renameGroup(oldName, newName string) {
	if newName == "" || newName == oldName {
		return
	}
	for _, g := range su.a.settings.GroupOrder {
		if g == newName {
			su.status.Set("分组已存在：" + newName)
			return
		}
	}
	for i, g := range su.a.settings.GroupOrder {
		if g == oldName {
			su.a.settings.GroupOrder[i] = newName
		}
	}
	for i, g := range su.a.settings.HiddenGroups {
		if g == oldName {
			su.a.settings.HiddenGroups[i] = newName
		}
	}
	for i := range su.a.settings.Commands {
		if p := su.a.settings.Commands[i].Group; p != nil && strings.TrimSpace(*p) == oldName {
			v := newName
			su.a.settings.Commands[i].Group = &v
		}
	}
	su.saveCurrent()
	su.remapCardGroups(oldName, newName)
	su.syncGroups()
	su.refreshDirty()
	su.goRoute("group:" + newName)
	su.status.Set("已重命名为 " + newName)
}

func (su *settingsUI) deleteGroup(name string) {
	res, err := mygo.Dialog.Message(mygo.MessageOptions{
		Parent:             su.win,
		Type:               mygo.MessageWarning,
		Title:              "删除分组？",
		Message:            "删除「" + name + "」后，组内命令会移到未分组。此操作不可撤销。",
		Buttons:            []string{"删除分组", "取消"},
		DefaultButton:      0,
		CancelButton:       1,
		DestructiveButtons: []int{0},
	})
	if err != nil || res.Button != 0 {
		return
	}
	order := make([]string, 0, len(su.a.settings.GroupOrder))
	for _, g := range su.a.settings.GroupOrder {
		if g != name {
			order = append(order, g)
		}
	}
	su.a.settings.GroupOrder = order
	su.a.settings.HiddenGroups = palette.PruneHiddenGroups(su.a.settings.HiddenGroups, su.a.settings.Commands, order)
	for i := range su.a.settings.Commands {
		if p := su.a.settings.Commands[i].Group; p != nil && strings.TrimSpace(*p) == name {
			su.a.settings.Commands[i].Group = nil
		}
	}
	su.saveCurrent()
	su.remapCardGroups(name, "")
	su.syncGroups()
	su.refreshDirty()
	su.goRoute("all")
	su.status.Set("已删除分组 " + name)
}

// moveGroupBefore 把拖拽的分组移动到目标分组之前（拖拽排序）。
func (su *settingsUI) moveGroupBefore(drag, target string) {
	order := palette.MoveGroupBefore(su.a.settings.GroupOrder, su.a.settings.Commands, drag, target)
	if slices.Equal(order, su.a.settings.GroupOrder) {
		return
	}
	su.a.settings.GroupOrder = order
	su.saveCurrent()
	su.syncGroups()
	su.a.rebuild()
}

// moveCommandToGroup 把命令拖进分组（空字符串=未分组）。
func (su *settingsUI) moveCommandToGroup(id, group string) {
	idx := indexOfCommand(su.cards, id)
	if idx < 0 {
		return
	}
	c := su.cards[idx]
	if strings.TrimSpace(c.group.Peek()) == group {
		return
	}
	c.group.Set(group)
	// 只落盘这条命令的分组，不触发 apply：避免把别的未保存编辑悄悄提交或丢弃。
	for i := range su.a.settings.Commands {
		if su.a.settings.Commands[i].ID == id {
			if group == "" {
				su.a.settings.Commands[i].Group = nil
			} else {
				g := group
				su.a.settings.Commands[i].Group = &g
			}
			break
		}
	}
	su.saveCurrent()
	su.syncGroups()
	su.refreshDirty()
	su.a.rebuild()
	if group == "" {
		su.status.Set("已移动到未分组")
	} else {
		su.status.Set("已移动到 " + group)
	}
}
