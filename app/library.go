package main

import (
	"log"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"menubar-executor/internal/config"
	"menubar-executor/internal/history"
	"menubar-executor/internal/library"
)

// 原生红绿灯的几何：位置写进 WindowOptions（settings_window.go），头部的
// 排版得对上它。圆点直径 14pt，所以圆心在 trafficLightTop + trafficLightRadius。
const (
	trafficLightLeft   = 20
	trafficLightTop    = 18
	trafficLightRadius = 7

	libSidebarWidth = 240
	libListWidth    = 360
)

// vibrancyBg 在系统启用毛玻璃时用 glass，关闭透明效果或离线渲染时回落到 solid。
func vibrancyBg(c *ui.Context, glass, solid style.Color) style.Attr {
	return style.Dynamic(func() style.Attr {
		if c.Vibrancy().Get() {
			return style.Background(glass)
		}
		return style.Background(solid)
	})
}

var (
	// 左边留 88：原生红绿灯（TrafficLightPosition 20,18，实测圆点占窗口内
	// x 21–79、y 18–32，圆心在 25）画在这个头部上面，标题得从它们右边开始，
	// 否则会被盖住。底部留 5 是把行内容抬上去：55 高的行原本居中在 27.5，
	// 减 5 之后中心落到 25，正好压在圆心那条水平线上。挪的是文字，不是红绿灯。
	libHeader     = style.Of(style.Direction(style.Horizontal), style.Height(55), style.Width(style.Fill))
	libHeaderSide = style.Of(style.Direction(style.Horizontal), style.Width(libSidebarWidth), style.Height(55), style.Padding(0, 12, 5, 88), style.Align(style.Center), style.NoShrink(true))
	libTitle      = style.Of(style.FontSize(12.5), style.FontWeight(600), style.TextColor(colText))
	libSide       = style.Of(style.Width(libSidebarWidth), style.Height(style.Fill))
	libSideScroll = style.Of(style.Padding(8, 10, 10, 10), style.Gap(2))
	libNavRow     = style.Of(style.Direction(style.Horizontal), style.Height(32), style.Padding(0, 10), style.Gap(9), style.Align(style.Center), style.Radius(8), style.Width(style.Fill))
	libNavGroup   = style.Of(style.Direction(style.Horizontal), style.Height(30), style.Padding(0, 10), style.Gap(8), style.Align(style.Center), style.Radius(8), style.Width(style.Fill))
	libNavText    = style.Of(style.FontSize(12.5), style.TextColor(colText))
	libNavIcon    = style.Of(style.FontSize(13.5), style.TextColor(colMuted), style.NoShrink(true))
	libNavIconSel = style.Of(style.FontSize(13.5), style.TextColor(colSelectedRow), style.NoShrink(true))
	libContent    = style.Of(style.Grow(1), style.Height(style.Fill), style.Background(colMaterial))
	libListCol    = style.Of(style.Width(libListWidth), style.Height(style.Fill), style.Background(colSurface))
	libListHead   = style.Of(style.Direction(style.Horizontal), style.Height(48), style.Padding(0, 16), style.Align(style.Center), style.Gap(10))
	libListTitle  = style.Of(style.FontSize(15), style.FontWeight(600), style.TextColor(colText))
	libSmallBtn   = style.Of(style.FontSize(11), style.Height(26), style.Padding(0, 8), style.Radius(6), style.Background(style.Transparent), style.BorderWidth(1), style.BorderColor(colLine), style.TextColor(colMuted))
	libSearchBox  = style.Of(style.Height(40), style.Padding(0, 12, 8, 12))
	// SearchField 自带左侧 28pt 放大镜内边距，这里只留右侧清空按钮位，不覆盖左侧内边距。
	libSearchIn            = style.Of(style.Height(32), style.FontSize(13), style.PaddingRight(26), style.Radius(8), style.Background(colChrome), style.BorderWidth(0), style.Focused(style.BorderWidth(0)))
	libListScroll          = style.Of(style.Grow(1), style.Padding(4, 8, 16, 8), style.Background(style.Transparent))
	libListScrollbarInsets = style.Pad(0, 0, 10, 0)
	libTags                = style.Of(style.Direction(style.Horizontal), style.Gap(4), style.Align(style.Center))
	libTag                 = style.Of(style.FontSize(9.5), style.Padding(1, 5), style.Radius(4), style.Background(colSubtle), style.TextColor(colMuted))
	libTagAuto             = style.Of(style.FontSize(9.5), style.Padding(1, 5), style.Radius(4), style.Background(colSubtle), style.TextColor(colSelectedText))
	libTagFailure          = style.Of(style.FontSize(9.5), style.Padding(1, 5), style.Radius(4), style.Background(colPillErrBg), style.TextColor(colPillErrText))
	libTagNew              = style.Of(libTag, style.Background(colSelection), style.BorderWidth(1), style.BorderColor(colSelectionBorder), style.TextColor(colSelectedText))
	libDirtyDot            = style.Of(style.Width(6), style.Height(6), style.Radius(3), style.Background(colAccent), style.NoShrink(true))
	libNavCount            = style.Of(style.Direction(style.Horizontal), style.MinWidth(18), style.Height(17), style.Padding(0, 5), style.Radius(9), style.Align(style.Center), style.Justify(style.Center), style.Background(colSelection), style.NoShrink(true))
	libNavCountText        = style.Of(style.FontSize(10.5), style.FontWeight(600), style.Font("monospace"), style.TextColor(colSelectedText))
	libRow                 = style.Of(style.Direction(style.Horizontal), style.Height(40), style.Padding(0, 12), style.Gap(10), style.Align(style.Center), style.Radius(8), style.Width(style.Fill), style.BorderWidth(1), style.BorderColor(style.Transparent))
	libRowSel              = style.Of(libRow, style.Background(colSelection), style.BorderColor(colSelectionBorder))
	libRowDrop             = style.Of(libRow, style.Background(colSelection), style.BorderColor(colAccent))
	libRowName             = style.Of(style.FontSize(13), style.FontWeight(500), style.TextColor(colText), style.SingleLine(true))
	libRowNameSel          = style.Of(style.FontSize(13), style.FontWeight(500), style.TextColor(colSelectedRow), style.SingleLine(true))
	libInspector           = style.Of(style.Grow(1), style.Height(style.Fill), style.Background(colMaterial))
	libFieldLabel          = style.Of(style.FontSize(10.5), style.FontWeight(500), style.TextColor(colMuted), style.Height(15))
	libInput               = style.Of(style.Height(36), style.FontSize(13), style.Padding(0, 8), style.Radius(8), style.Background(colSurface), style.BorderWidth(1), style.BorderColor(colLine))
	libHint                = style.Of(style.FontSize(10), style.TextColor(colMuted))
	libOptionRow           = style.Of(style.Direction(style.Horizontal), style.Width(style.Fill), style.Height(30), style.Align(style.Center), style.Gap(10))
	libBottomBar           = style.Of(style.Direction(style.Horizontal), style.Height(52), style.Padding(0, 20), style.Align(style.Center), style.Gap(10), style.Background(colMaterial), style.BorderWidth(1, 0, 0, 0), style.BorderColor(colLine))
	libSecondaryBtn        = style.Of(style.FontSize(11), style.Height(28), style.Padding(0, 12), style.Radius(6), style.Background(colSubtle), style.TextColor(colText))
	libPrimaryBtn          = style.Of(style.FontSize(11), style.Height(28), style.Padding(0, 12), style.Radius(6), style.Background(colAccent), style.TextColor(style.RGB(255, 255, 255)))
	libSectionCard         = style.Of(style.Background(colSurface), style.Radius(12), style.BorderWidth(1), style.BorderColor(colLine), style.Padding(0, 16))
	libSetRow              = style.Of(style.Direction(style.Horizontal), style.Padding(10, 0), style.Gap(24), style.Align(style.Center), style.Width(style.Fill))
	// 设置页右侧控件的统一宽度。窗口主题把焦点环画在控件内侧（applyInsetFocusRing），
	// 聚焦不改变控件外沿，录制器与下拉在静止和聚焦时右边缘都对齐。
	libSetWidth = style.Of(style.Width(160))
)

func (su *settingsUI) goRoute(r library.Route) {
	su.route.Set(r)
	if r.Kind == library.RouteHistory {
		su.refreshHistory()
	}
}

func (su *settingsUI) body() {
	c := ui.Current()
	rootBg := vibrancyBg(c, style.Transparent, colSurface)
	c.Root().Style(rootBg)
	// 窗口主题换成内嵌焦点环的版本，并跟随系统偏好：Watch 的 apply 里写主题是允许的，
	// 直接写在视图体里会被当作“渲染期间写信号”。
	ui.Watch(func() ui.Preferences { return c.Preferences() }, func(p, _ ui.Preferences) {
		applyInsetFocusRing(c, p)
	})
	ui.Watch(su.dirty, func(isDirty, _ bool) {
		if !isDirty {
			su.a.flushPendingExternalReload()
		}
	})
	su.shortcuts()
	ui.Column().Style(style.Of(style.Width(style.Fill), style.Height(style.Fill)), rootBg).Children(func() {
		su.headerBar()
		ui.Row().Style(style.Of(style.Direction(style.Horizontal), style.Grow(1), style.Height(0))).Children(func() {
			su.sidebarLib()
			ui.Box().Style(libContent).Children(func() {
				ui.Show(func() bool { return su.route.Get().IsCommands() }, func() { su.commandsRoute() })
				ui.Show(func() bool { return su.route.Get().Kind == library.RouteHistory }, func() { su.historyRoute() })
				ui.Show(func() bool { return su.route.Get().Kind == library.RouteSettings }, func() { su.settingsRoute() })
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

func (su *settingsUI) shortcuts() {
	ui.Shortcut(ui.Cmd, ui.KeyS, func() {
		if su.route.Get().IsCommands() {
			su.saveSelectedCard()
		}
	})
	ui.Shortcut(ui.Cmd, ui.KeyN, func() {
		if su.route.Get().IsCommands() {
			su.addCommand()
		}
	})
	ui.Shortcut(ui.Cmd, ui.KeyO, func() { su.importSettings() })
	ui.Shortcut(ui.Cmd, ui.KeyU, func() { su.a.sys.checkForUpdates() })
	ui.Shortcut(ui.Cmd, ui.KeyH, func() { su.goRoute(library.HistoryRoute()) })
	// 旧版有应用菜单，⌘Q 系统级可用；新版没有菜单栏，命令库窗口有焦点时补上。
	ui.Shortcut(ui.Cmd, ui.KeyQ, mygo.App.Quit)
	ui.Shortcut(0, ui.KeyEscape, func() {
		if !su.route.Get().IsCommands() {
			su.goRoute(library.AllRoute())
			return
		}
		su.requestClose()
	})
}

func (su *settingsUI) requestClose() {
	log.Printf("关闭命令库 dirty=%v", su.dirty())
	if su.dirty() {
		res, err := su.a.sys.showMessage(mygo.MessageOptions{
			Parent:             su.win,
			Type:               mygo.MessageWarning,
			Title:              "放弃未保存的更改？",
			Message:            su.closeConfirmMessage(),
			Buttons:            []string{"保存并关闭", "放弃更改", "取消"},
			DefaultButton:      0,
			CancelButton:       2,
			DestructiveButtons: []int{1},
		})
		if err != nil {
			return
		}
		if !su.applyCloseChoice(res.Button) {
			return
		}
		su.win.Hide()
		return
	}
	su.a.flushPendingExternalReload()
	su.win.Hide()
}

// applyCloseChoice 执行「放弃未保存的更改？」里的选择，返回窗口能不能关掉。
// 「保存并关闭」写不成功就留住窗口：失败提示只在窗口里看得见，关掉等于什么
// 都没说，用户还会以为改动存上了。「放弃更改」那条不必再提示一次——窗口马上
// 就藏起来，用户看不到。
func (su *settingsUI) applyCloseChoice(button int) bool {
	switch button {
	case 0:
		return su.commit()
	case 1:
		su.a.loadSettings()
		su.resetCards()
		return true
	}
	return false
}

// mygo 的 Text 放进带背景/固定高度的盒子后按基线排版，不会垂直居中；
// 用 ButtonBase + centeredRow 自组按钮，高度/内边距完全可控。
func (su *settingsUI) baseBtn(label string, h, px, bw float32, bg, fg, border, hover style.Color, fn func()) ui.Element {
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
	return b
}

func (su *settingsUI) primaryBtn(label string, fn func()) ui.Element {
	return su.baseBtn(label, 26, 12, 0, colAccent, style.RGB(255, 255, 255), style.Transparent, style.RGB(0, 113, 227), fn)
}

func (su *settingsUI) secondaryBtn(label string, fn func()) ui.Element {
	return su.baseBtn(label, 26, 12, 0, colSubtle, colText, style.Transparent, colLine, fn)
}

func (su *settingsUI) smallBtn(label string, fn func()) ui.Element {
	return su.baseBtn(label, 24, 10, 1, style.Transparent, colMuted, colLine, colSubtle, fn)
}

// plainBtn 是检查器底栏/设置页用的无底色文字按钮，与 primaryBtn 同高，保证基线一致。
func (su *settingsUI) plainBtn(label string, fn func()) ui.Element {
	return su.baseBtn(label, 26, 10, 0, style.Transparent, colText, style.Transparent, colSubtle, fn)
}

// playIcon 是检查器底栏「试跑」前的三角图标，对齐 site 的 PLAY_SVG。
var playIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor"><path d="M7 4v16l13-8z"/></svg>`))

// runBtn 是底栏唯一的带框按钮「试跑」：直接用 mygo 原生 Button，底色/边框/hover/
// 焦点环都走原生实现（对应 site 的 .foot-btn）。高度写死 26，才能和旁边的
// plainBtn、primaryBtn 对齐在同一条基线上。
//
// running 为真时换成进行态：文案点明在跑，按钮停用。停用不只是外观——它挡掉
// 连点，试跑的结果弹窗是模态的，两次会排着弹。
func (su *settingsUI) runBtn(running func() bool, fn func()) {
	// 文案和停用都交给框架绑定：传函数而不是先取值，变化时才只更新这两处，
	// 不必等整个视图重建。
	label := func() string {
		if running() {
			return "试跑中…"
		}
		return "试跑"
	}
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
	b.Disabled(running)
}

// headerBar 是窗口自己的标题栏。红绿灯用原生的（TrafficLightPosition 挪进
// 头部），左侧与侧栏同宽并保持透光毛玻璃，右侧与当前内容区同底，形成
// 原生 macOS 全高侧栏分栏视觉，不再在设置/列表上方切出一条突兀的透明横带。
func (su *settingsUI) headerBar() {
	sideBg := vibrancyBg(ui.Current(), colSideGlass, colSideSurface)
	isSettings := func() bool { return su.route != nil && su.route.Get().Kind == library.RouteSettings }
	ui.Row().Style(libHeader).DragWindow().Children(func() {
		ui.Row().Style(libHeaderSide, sideBg).DragWindow().Children(func() {
			ui.Text("MenuBarExecutor").Style(style.Of(libTitle, style.Padding(0, 0, 0, 0)))
		})
		ui.Show(isSettings, func() {
			ui.Box().Style(style.Of(style.Grow(1), style.Height(55), style.Background(colSubtle), style.BorderWidth(0, 0, 0, 1), style.BorderColor(colLine))).DragWindow()
		}, func() {
			ui.Row().Style(style.Of(style.Grow(1), style.Height(55), style.Direction(style.Horizontal))).DragWindow().Children(func() {
				ui.Box().Style(style.Of(style.Width(libListWidth), style.Height(55), style.Background(colSurface), style.BorderWidth(0, 0, 0, 1), style.BorderColor(colLine))).DragWindow()
				ui.Divider()
				ui.Box().Style(style.Of(style.Grow(1), style.Height(55), style.Background(colMaterial))).DragWindow()
			})
		})
	})
}

func (su *settingsUI) sidebarLib() {
	sideBg := vibrancyBg(ui.Current(), colSideGlass, colSideSurface)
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
	nav := func(target library.Route, icon *ui.SVG, label string, count func() int) {
		h := ui.NewSignal(false)
		active := func() bool { return su.route.Get() == target }
		ui.Row().Style(libNavRow, rowBg(active, h)).
			OnHover(func(in bool) { h.Set(in) }).
			OnClick(func() { su.goRoute(target) }).
			Children(func() {
				ui.Icon(icon).Style(style.Dynamic(func() style.Attr {
					if active() {
						return libNavIconSel
					}
					return libNavIcon
				}))
				ui.Text(label).Style(style.Dynamic(func() style.Attr {
					if active() {
						return style.Of(libNavText, style.FontWeight(500), style.TextColor(colSelectedRow))
					}
					return libNavText
				}))
				if count == nil {
					return
				}
				countMemo := ui.NewMemo(count)
				ui.Text("").Style(style.Of(style.Grow(1)))
				// mygo 没有数字徽标控件，这个圆角计数胶囊只能自绘。
				ui.Show(func() bool { return countMemo.Get() > 0 }, func() {
					ui.Row().Style(libNavCount).Children(func() {
						ui.Text(func() string { return strconv.Itoa(countMemo.Get()) }).Style(libNavCountText)
					})
				})
			})
	}

	ui.Column().Style(libSide, sideBg).Children(func() {
		ui.ScrollView().Style(style.Of(style.Grow(1), style.Height(0))).Children(func() {
			ui.Column().Style(libSideScroll).Children(func() {
				nav(library.AllRoute(), iconTerminal, "全部命令", su.dirtyCount)

				ui.Row().Style(style.Of(style.Direction(style.Horizontal), style.Padding(18, 10, 6, 10), style.Align(style.Center), style.Gap(6))).Children(func() {
					ui.Text("分组").Style(style.Of(style.FontSize(11.5), style.FontWeight(600), style.TextColor(colMuted), style.Grow(1)))
					ui.ButtonBase().Label("新建分组").Style(style.Of(
						style.Width(20), style.Height(20), style.Radius(5),
						style.Align(style.Center), style.Justify(style.Center),
						style.Hover(style.Background(colSideHover)),
					)).OnClick(func() {
						su.newGroupSheet()
					}).Children(func() {
						ui.Icon(iconPlus).Style(style.Of(style.FontSize(12), style.TextColor(colMuted)))
					})
				})
				ui.For(su.groups, func(name string) string { return name }, func(name string) {
					h := ui.NewSignal(false)
					moreOpen := ui.NewSignal(false)
					active := func() bool { return su.route.Get() == library.GroupRoute(name) }
					vis := su.groupVisible[name]
					buildGroupMenu := func(m *ui.Menu) {
						m.Item("重命名分组…").OnClick(func() {
							su.renameGroupSheet(name)
						})
						if vis != nil && !vis.Peek() {
							m.Item("显示分组").OnClick(func() { su.setGroupVisible(name, true) })
						} else {
							m.Item("隐藏分组").OnClick(func() { su.setGroupVisible(name, false) })
						}
						m.Separator()
						m.Item("上移").OnClick(func() { su.moveGroup(name, -1) })
						m.Item("下移").OnClick(func() { su.moveGroup(name, 1) })
						m.Separator()
						m.Item("删除分组").Danger().OnClick(func() { su.deleteGroup(name) })
					}
					row := ui.Row().Style(libNavGroup, rowBg(active, h)).
						OnHover(func(in bool) { h.Set(in) }).
						OnClick(func() { su.goRoute(library.GroupRoute(name)) }).
						Drag("g:" + name).
						OnDrop(func(v string, _ ui.Point) {
							if id, ok := dragCommandID(v); ok {
								su.moveCommandToGroup(id, name)
								return
							}
							if g, ok := strings.CutPrefix(v, "g:"); ok {
								su.moveGroupBefore(g, name)
							}
						}).
						Children(func() {
							ui.Text(name).Style(style.Dynamic(func() style.Attr {
								switch {
								case active():
									return style.Of(style.FontSize(12.5), style.FontWeight(500), style.TextColor(colSelectedRow))
								case vis != nil && !vis.Get():
									return style.Of(style.FontSize(12.5), style.TextColor(colMuted))
								}
								return style.Of(style.FontSize(12.5), style.TextColor(colText))
							}))
							ui.Text("").Style(style.Of(style.Grow(1)))
							ui.Show(func() bool { return vis != nil && !vis.Get() }, func() {
								ui.Icon(iconEyeOff).Style(style.Of(style.FontSize(12), style.TextColor(colMuted), style.NoShrink(true)))
							})
							// 可见的「⋯」编辑入口：平时柔和露出提示分组可管理，悬停/选中/展开时提亮，
							// 菜单与右键复用同一套原生 Menu（自带悬停高亮与危险项红色样式）。
							moreBtn := ui.ButtonBase().Label("编辑分组 " + name).Style(style.Dynamic(func() style.Attr {
								opacity := float32(0.48)
								if h.Get() || active() || moreOpen.Get() {
									opacity = 1
								}
								return style.Of(
									style.Width(20), style.Height(20), style.Radius(5),
									style.Align(style.Center), style.Justify(style.Center),
									style.NoShrink(true), style.Opacity(opacity),
									style.Hover(style.Background(colSideHover)),
								)
							})).Children(func() {
								ui.Icon(iconEllipsis).Style(style.Dynamic(func() style.Attr {
									if active() {
										return style.Of(style.FontSize(13), style.TextColor(colSelectedRow))
									}
									return style.Of(style.FontSize(13), style.TextColor(colMuted))
								}))
							})
							moreBtn.PopoverMenuButton(buildGroupMenu, ui.PopoverMenuButtonOptions{
								Placement: ui.Placement{Align: style.End},
								Open:      moreOpen,
							})
						})
					row.ContextMenu(buildGroupMenu)
				})
				ui.Show(func() bool { return len(su.groups.Get()) > 0 }, func() {
					vis := su.ungroupedVisible
					h := ui.NewSignal(false)
					active := func() bool { return su.route.Get() == library.UngroupedRoute() }
					ui.Row().Style(libNavGroup, rowBg(active, h)).
						OnHover(func(in bool) { h.Set(in) }).
						OnClick(func() { su.goRoute(library.UngroupedRoute()) }).
						OnDrop(func(v string, _ ui.Point) {
							if id, ok := dragCommandID(v); ok {
								su.moveCommandToGroup(id, "")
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
		ui.Box().Style(style.Of(style.Padding(0, 10))).Children(func() {
			ui.Divider()
		})
		ui.Column().Style(style.Of(style.Padding(10, 10, 14, 10), style.Gap(2))).Children(func() {
			nav(library.HistoryRoute(), iconClock, "执行历史", nil)
			nav(library.SettingsRoute(), iconSliders, "设置", nil)
		})
	})
}

func (su *settingsUI) visibleCards() []*commandCard {
	q := strings.ToLower(strings.TrimSpace(su.listQ.Get()))
	route := su.route.Get()
	cards := su.cardsSig.Get()
	_, scoped := route.Scope()
	if q == "" && !scoped {
		return cards
	}
	out := make([]*commandCard, 0, len(cards))
	for _, c := range cards {
		g := c.group.Get()
		if !route.MatchesGroup(g) {
			continue
		}
		if q == "" || route.MatchesText(c.name.Get(), c.command.Get(), g, q) {
			out = append(out, c)
		}
	}
	return out
}

func (su *settingsUI) listTitle() string {
	return su.route.Get().ListTitle(su.listQ.Get())
}

func (su *settingsUI) listPlaceholder() string {
	return su.route.Get().ListPlaceholder()
}

func (su *settingsUI) commandsRoute() {
	ui.Row().Style(style.Of(style.Direction(style.Horizontal), style.Width(style.Fill), style.Height(style.Fill))).Children(func() {
		ui.Column().Style(style.Of(libListCol, style.BorderColor(colLine), style.BorderWidth(0, 0, 0, 1))).Children(func() {
			ui.Row().Style(libListHead).Children(func() {
				ui.Text(func() string { return su.listTitle() }).Style(libListTitle)
				ui.Text("").Style(style.Of(style.Grow(1)))
				ui.ButtonBase().Label("添加命令").Style(style.Of(
					style.Width(26), style.Height(26), style.Radius(6),
					style.Align(style.Center), style.Justify(style.Center),
					style.BorderWidth(1), style.BorderColor(colLine),
					style.Hover(style.Background(colSubtle)),
				)).OnClick(func() { su.addCommand() }).Children(func() {
					ui.Icon(iconPlus).Style(style.Of(style.FontSize(13), style.TextColor(colMuted)))
				})
			})
			ui.Row().Style(libSearchBox).Children(func() {
				t := ui.SearchField(su.listQ).Placeholder(func() string { return su.listPlaceholder() }).Style(style.Of(libSearchIn, style.Width(style.Fill)))
				t.Label("搜索命令")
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
				}).RowHeight(42).
					Select(su.selCmd).
					KeepAccent().
					SelectionColor(style.Transparent).
					RowStyle(style.Of(style.Padding(1, 0))).
					OnActivate(func(c *commandCard) {
						su.selCmd.Set(c.id)
					}).
					Style(libListScroll).
					ScrollbarInsets(libListScrollbarInsets)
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
	over := ui.NewSignal(false)
	// 拖拽走 "c:<id>" 这一个值：既能落到侧栏分组上换组，也能落到同列表的
	// 另一行上排序。不给框架的 Reorder 是因为它独占行的拖拽值（内部 rowDrag），
	// 换成它就没法再把命令拖进分组。代价是没有 Reorder 的插入线和贴边自动
	// 滚动，长列表跨屏要滚到目标行再拖。
	row := ui.Row().Style(style.Dynamic(func() style.Attr {
		switch {
		case over.Get():
			return libRowDrop
		case selected():
			return libRowSel
		case h.Get():
			return style.Of(libRow, style.Background(colSubtle))
		}
		return libRow
	})).
		OnHover(func(in bool) { h.Set(in) }).
		OnClick(func() { su.selCmd.Set(c.id) }).
		Drag("c:" + c.id)
	row.OnDragOver(func(v string, in bool) {
		id, ok := dragCommandID(v)
		over.Set(ok && in && id != c.id)
	})
	row.OnDrop(func(v string, at ui.Point) {
		if id, ok := dragCommandID(v); ok {
			su.moveCommandTo(id, c.id, at.Y > row.Bounds().Center().Y)
		}
	})
	row.Children(func() {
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
			// 行尾标记：没保存过的新行贴「新增」，改过的行点个圆点，两者互斥。
			ui.Show(func() bool { return su.cardIsNew(c) }, func() { ui.Text("新增").Style(libTagNew) })
			ui.Show(func() bool { return su.cardDirty(c) && !su.cardIsNew(c) }, func() {
				// mygo 没有徽标/圆点控件，图标控件又不吃主题着色，这个 6pt 圆点只能自绘。
				ui.Box().Label("未保存").Style(libDirtyDot)
			})
		})
	})
}

func (su *settingsUI) inspector() {
	selectedCard := ui.NewMemo(func() *commandCard {
		id := su.selCmd.Get()
		cards := su.cardsSig.Get()
		if i := indexOfCommand(cards, id); i >= 0 {
			return cards[i]
		}
		return nil
	})
	ui.Dynamic(func() {
		c := selectedCard.Get()
		if c == nil {
			ui.Column().Style(style.Of(style.Grow(1), style.Align(style.Center), style.Direction(style.Vertical), style.Gap(8), style.Padding(24))).Children(func() {
				ui.Text("选择一条命令").Style(style.Of(style.FontSize(13), style.FontWeight(500), style.TextColor(colText)))
				ui.Text("从左边的列表选择命令，或新建一条。").Style(style.Of(style.FontSize(11), style.TextColor(colMuted)))
				su.smallBtn("添加命令", func() { su.addCommand() })
			})
			return
		}
		su.inspectorFor(c)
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
				field("工作目录（可空）")
				ui.TextInput(c.dir).Placeholder("~ 或绝对路径").Style(style.Of(libInput, style.Width(style.Fill)))
				ui.Text("支持 ~，留空使用默认目录。").Style(style.Of(libHint, style.Padding(4, 0)))
				ui.Text("").Style(style.Of(style.Height(8)))
				su.optionRow(c.auto, "打开面板时自动执行", "每次打开都会运行")
				su.optionRow(c.direct, "直接执行", "跳过 ~/.zshrc")
				su.optionRow(c.notify, "手动执行完成后通知", "")
				su.optionRow(c.hidden, "在命令面板中隐藏", "自动执行同时暂停")
				ui.Show(func() bool { return c.auto.Get() && c.hidden.Get() }, func() {
					ui.Row().Style(style.Of(style.Direction(style.Horizontal), style.Align(style.Center), style.Padding(8, 10), style.Gap(8), style.Radius(8), style.Background(colSubtle), style.BorderWidth(1), style.BorderColor(colLine), style.MarginTop(8))).Children(func() {
						ui.Icon(iconInfo).Style(style.Of(style.FontSize(13), style.TextColor(colMuted), style.NoShrink(true)))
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
			su.runBtn(su.isRunning, func() { su.dryRun(c) })
			su.plainBtn("删除", func() {
				if i := indexOfCommand(su.cards, c.id); i >= 0 {
					su.deleteCard(i)
				}
			})
			ui.Text("").Style(style.Of(style.Grow(1)))
			su.plainBtn("撤销", func() {
				if su.undoCard(c.id) {
					notify("已撤销")
				}
			}).Disabled(func() bool { return !su.cardDirty(c) })
			su.primaryBtn("保存更改", func() {
				if su.saveCard(c.id) {
					su.markPrefsSaved()
				}
			}).Disabled(func() bool { return !su.cardDirty(c) })
		})
	})
}

func (su *settingsUI) optionRow(sig *ui.Signal[bool], label, hint string) {
	// 用原生 Switch：轨道、滑块动画、焦点圈、空格切换、读屏的 switch role
	// 都是框架的，外观跟系统的开关一致，不必自己画。
	ui.Row().Style(libOptionRow).Children(func() {
		ui.Switch(sig, label).Style(style.Of(style.FontSize(11.5), style.TextColor(colText)))
		if hint != "" {
			ui.Text(hint).Style(style.Of(style.FontSize(10), style.TextColor(colMuted)))
		}
	})
}

func (su *settingsUI) settingsRoute() {
	ui.Column().Style(style.Of(style.Grow(1), style.Height(style.Fill), style.Background(colSubtle), style.BorderWidth(0, 0, 0, 1), style.BorderColor(colLine))).Children(func() {
		ui.ScrollView().Style(style.Of(style.Grow(1), style.Height(0))).Children(func() {
			ui.Column().Style(style.Of(style.Padding(4, 32, 28, 32), style.Gap(16), style.MaxWidth(740))).Children(func() {
				ui.Row().Style(style.Of(style.Direction(style.Horizontal), style.Padding(0, 4, 4, 4), style.Align(style.Center), style.Gap(10))).Children(func() {
					ui.Text("设置").Style(style.Of(style.FontSize(20), style.FontWeight(600), style.TextColor(colText)))
					ui.Text("").Style(style.Of(style.Grow(1)))
					ui.Text(currentVersion()).Style(style.Of(style.FontSize(11), style.Font("monospace"), style.TextColor(colMuted)))
				})
				su.setSection("呼出与输入", func(row func(title, hint string, control func())) {
					row("全局快捷键", "呼出面板", func() {
						ui.ShortcutRecorder(su.shortcutKey).
							OnRecording(func(recording bool) {
								if recording {
									su.a.suspendShortcut()
									return
								}
								acc := su.shortcutKey.Peek().Accelerator()
								if err := su.a.applyShortcut(acc); err != nil {
									notifyFail("快捷键不可用", err.Error())
									su.shortcutKey.Set(parseAccelerator(su.a.shortcuts.intent))
									return
								}
								notify("快捷键: " + shortcutLabel(acc))
							}).
							Style(libSetWidth)
					})
					row("面板输入法", "打开面板时切换", func() {
						ui.Select(su.inputSource, su.inputNames).Style(libSetWidth).OnChange(func() { su.prefsChanged() })
					})
				})
				su.setSection("启动、通知与更新", func(row func(title, hint string, control func())) {
					row("登录时启动", "使用系统登录项", func() {
						ui.Switch(su.launchAtLogin, "").OnChange(func() { su.prefsChanged() })
					})
					row("系统通知", "失败时发送", func() {
						su.plainBtn("打开系统设置 ↗", func() {
							_ = mygo.Shell.OpenExternal("x-apple.systempreferences:com.apple.Notifications-Settings.extension")
						})
					})
					row("自动检查更新", "每天一次", func() {
						ui.Switch(su.autoCheck, "").OnChange(func() { su.setAutoCheckPref() })
					})
					row("自动下载更新", "后台发现新版就装，重启生效", func() {
						ui.Switch(su.autoDownload, "").OnChange(func() { su.setAutoDownloadPref() })
					})
					row("检查更新", "打开更新窗口", func() {
						su.plainBtn("检查更新", func() { su.a.sys.checkForUpdates() })
					})
				})
				su.setSection("配置文件", func(row func(title, hint string, control func())) {
					row("备份与恢复", "导出 / 导入 settings.json", func() {
						ui.Row().Style(style.Of(style.Direction(style.Horizontal), style.Gap(8))).Children(func() {
							su.plainBtn("导出", func() { su.exportSettings() })
							su.plainBtn("导入…", func() { su.importSettings() })
						})
					})
					row("配置路径", "", func() {
						ui.Row().Style(style.Of(style.Direction(style.Horizontal), style.Gap(8), style.Align(style.Center))).Children(func() {
							ui.Text(su.a.settingsPath).Style(style.Of(style.FontSize(12), style.Font("monospace"), style.TextColor(colMuted), style.SingleLine(true), style.Width(380)))
							su.plainBtn("在 Finder 中显示", func() { _ = mygo.Shell.OpenPath(filepath.Dir(su.a.settingsPath)) })
						})
					})
					row("退出应用", "", func() {
						su.plainBtn("退出", mygo.App.Quit)
					})
				})
			})
		})
	})
}

func (su *settingsUI) setSection(title string, body func(row func(title, hint string, control func()))) {
	ui.Text(title).Style(style.Of(style.FontSize(12), style.FontWeight(500), style.TextColor(colMuted), style.Padding(0, 0, 0, 4)))
	ui.Column().Style(libSectionCard).Children(func() {
		first := true
		body(func(rowTitle, hint string, control func()) {
			if !first {
				ui.Divider()
			}
			first = false
			ui.Row().Style(libSetRow).Children(func() {
				ui.Column().Style(style.Of(style.Grow(1), style.Gap(2))).Children(func() {
					ui.Text(rowTitle).Style(style.Of(style.FontSize(13), style.TextColor(colText)))
					if hint != "" {
						ui.Text(hint).Style(style.Of(style.FontSize(12), style.TextColor(colMuted)))
					}
				})
				control()
			})
		})
	})
}

func (su *settingsUI) historyRoute() {
	// 记录会变（执行完、清空），这里不能取快照：列表和空态都通过 recs 读信号。
	recs := func() []history.Record { return su.records.Get() }
	hint := "最近 100 条 · 自动执行不计入"
	clear := func() {
		res, err := su.a.sys.showMessage(mygo.MessageOptions{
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
	ui.Row().Style(style.Of(style.Direction(style.Horizontal), style.Width(style.Fill), style.Height(style.Fill))).Children(func() {
		// 与命令库保持一致的三栏：列表列（标题/列头/行） + ui.Divider() + 详情列。
		ui.Column().Style(style.Of(libListCol, style.BorderColor(colLine), style.BorderWidth(0, 0, 0, 1))).Children(func() {
			ui.Row().Style(libListHead).Children(func() {
				ui.Column().Style(style.Of(style.Gap(2))).Children(func() {
					ui.Text("执行历史").Style(libListTitle)
					ui.Text(func() string { return hint }).Style(style.Of(style.FontSize(10), style.TextColor(colMuted)))
				})
				ui.Text("").Style(style.Of(style.Grow(1)))
				su.smallBtn("清空", clear)
			})
			ui.Column().Style(style.Of(style.Gap(0), style.Padding(6, 20, 4, 20))).Children(func() {
				ui.Row().Style(style.Of(style.Direction(style.Horizontal), style.Height(20), style.Align(style.Center))).Children(func() {
					ui.Text("命令").Style(style.Of(style.FontSize(10), style.FontWeight(600), style.TextColor(colMuted), style.Grow(1)))
					ui.Text("时间").Style(style.Of(style.FontSize(10), style.FontWeight(600), style.TextColor(colMuted)))
				})
			})
			ui.Box().Style(style.Of(style.Grow(1), style.Height(0))).Children(func() {
				items := ui.NewMemoFunc(recs, slices.Equal)
				ui.List(items, func(r history.Record) string { return r.ID }, func(r history.Record, row ui.ListRow) {
					su.histRow(r, row)
				}).RowHeight(42).
					Select(su.histSel).
					KeepAccent().
					SelectionColor(style.Transparent).
					RowStyle(style.Of(style.Padding(1, 0))).
					OnActivate(func(r history.Record) { su.histSel.Set(r.ID) }).
					Style(libListScroll).
					ScrollbarInsets(libListScrollbarInsets)
				ui.Show(func() bool { return len(recs()) == 0 }, func() {
					ui.Text("暂无执行记录。").Style(style.Of(style.FontSize(12), style.TextColor(colMuted), style.Padding(16)))
				})
			})
		})
		ui.Divider()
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

type optHistoryRecord struct {
	rec history.Record
	ok  bool
}

func (su *settingsUI) histDetail() {
	selectedRec := ui.NewMemo(func() optHistoryRecord {
		id := su.histSel.Get()
		if id == "" {
			return optHistoryRecord{}
		}
		for _, r := range su.records.Get() {
			if r.ID == id {
				return optHistoryRecord{rec: r, ok: true}
			}
		}
		return optHistoryRecord{}
	})
	ui.Dynamic(func() {
		sel := selectedRec.Get()
		if !sel.ok {
			ui.Column().Style(style.Of(style.Grow(1), style.Align(style.Center), style.Direction(style.Vertical), style.Gap(8), style.Padding(24))).Children(func() {
				ui.Text("执行之后，记录会显示在这里").Style(style.Of(style.FontSize(13), style.FontWeight(500), style.TextColor(colText)))
				ui.Text("手动执行的命令会记录时间、原文、成败与输出。").Style(style.Of(style.FontSize(11), style.TextColor(colMuted)))
			})
			return
		}
		su.histDetailFor(sel.rec)
	})
}

func (su *settingsUI) histDetailFor(rec history.Record) {
	status := "成功"
	if !rec.Success {
		status = "失败"
	}
	pill := pillThemeFor(!rec.Success)
	block := style.Of(style.FontSize(11.5), style.Font("monospace"), style.Padding(12), style.Background(colSubtle), style.BorderWidth(1), style.BorderColor(colLine), style.Radius(8), style.Width(style.Fill))
	ui.ScrollView().Style(style.Of(style.Grow(1), style.Height(0))).Children(func() {
		ui.Column().Style(style.Of(style.Padding(22), style.Gap(6))).Children(func() {
			ui.Text(rec.CommandName).Style(style.Of(style.FontSize(19), style.FontWeight(600), style.TextColor(colText)))
			ui.Row().Style(style.Of(style.Direction(style.Horizontal), style.Gap(8), style.Align(style.Center))).Children(func() {
				ui.Row().Style(pill.pill).Children(func() {
					ui.Box().Style(pill.dot)
					ui.Text(status).Style(pill.text)
				})
				ui.Text(formatExecutedAt(rec.ExecutedAt) + " · 手动执行").Style(style.Of(style.FontSize(11), style.TextColor(colMuted)))
				ui.Text("").Style(style.Of(style.Grow(1)))
				if id, ok := su.findCommandForRecord(rec); ok {
					su.plainBtn("查看命令", func() { su.revealCommand(id) })
				}
				su.primaryBtn("重新执行", func() {
					su.a.run(commandForRecord(rec), true)
				})
			})
			ui.Text("命令").Style(style.Of(style.FontSize(10.5), style.FontWeight(600), style.TextColor(colMuted), style.Padding(16, 0, 6, 0)))
			ui.Text(rec.CommandText).Style(block)
			if strings.TrimSpace(rec.Failure) != "" {
				ui.Text("失败原因").Style(style.Of(style.FontSize(10.5), style.FontWeight(600), style.TextColor(colMuted), style.Padding(16, 0, 6, 0)))
				ui.Text(rec.Failure).Style(style.Of(block, style.TextColor(colFailure)))
			}
			ui.Row().Style(style.Of(style.Direction(style.Horizontal), style.Align(style.Center), style.Padding(16, 0, 6, 0))).Children(func() {
				ui.Text("输出").Style(style.Of(style.FontSize(10.5), style.FontWeight(600), style.TextColor(colMuted), style.Grow(1)))
				if strings.TrimSpace(rec.Output) != "" {
					su.smallBtn("复制输出", func() {
						su.a.sys.copyToClipboard(rec.Output)
						notify("已复制输出")
					})
				}
			})
			if strings.TrimSpace(rec.Output) == "" {
				ui.Text("（无输出）").Style(style.Of(block, style.TextColor(colMuted)))
			} else {
				ui.Text(rec.Output).Style(style.Of(block, style.MinHeight(120)))
			}
			ui.Text("每条记录最多保存 500 字符输出。").Style(style.Of(style.FontSize(10), style.TextColor(colMuted)))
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

func (su *settingsUI) findCommandForRecord(rec history.Record) (string, bool) {
	id := ""
	found := false
	su.a.store.View(func(st *config.Settings) {
		for i := range st.Commands {
			c := &st.Commands[i]
			if c.Name == rec.CommandName && c.Command == rec.CommandText {
				id = c.ID
				found = true
				return
			}
		}
	})
	return id, found
}

func (su *settingsUI) revealCommand(id string) {
	su.goRoute(library.AllRoute())
	if indexOfCommand(su.cards, id) >= 0 {
		su.selectCommand(id)
	}
}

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

func (su *settingsUI) resetCards() {
	su.resetFromStore()
	su.build()
}

func (su *settingsUI) selectCommand(id string) {
	su.selCmd.Set(id)
}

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

func formatExecutedAt(v string) string {
	return formatExecutedAtAt(v, time.Now())
}

func formatExecutedAtAt(v string, now time.Time) string {
	t, err := time.Parse(time.RFC3339, v)
	if err != nil {
		return v
	}
	t, now = t.Local(), now.Local()
	y, m, d := t.Date()
	ny, nm, nd := now.Date()
	if y == ny && m == nm && d == nd {
		return "今天 " + t.Format("15:04:05")
	}
	if yy, ym, yd := now.AddDate(0, 0, -1).Date(); y == yy && m == ym && d == yd {
		return "昨天 " + t.Format("15:04:05")
	}
	if y == ny {
		return t.Format("1月2日 15:04")
	}
	return t.Format("2006年1月2日 15:04")
}
