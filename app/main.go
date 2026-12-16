// MenuBarExecutor 是 macOS 菜单栏命令执行器的 Go/mygo 重写版。
//
// 阶段 2 垂直切片：托盘 + 全局快捷键 + 面板 + 搜索 + 执行 + 通知 + 历史。
// 与旧版 Swift 实现共享同一份 settings.json 与 history.json。
package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"log"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"

	"menubar-executor/internal/config"
	"menubar-executor/internal/history"
	"menubar-executor/internal/inputsource"
	"menubar-executor/internal/palette"
	"menubar-executor/internal/runner"
	"menubar-executor/internal/search"
)

//go:embed assets/tray.png
var trayIconPNG []byte

const (
	panelWidth  = 640
	panelHeight = 420
	minWidth    = 360
	minHeight   = 250
	maxWidth    = 800
	maxHeight   = 1000

	// 与旧版 ProcessRunner 的默认值一致。
	appName     = "MenuBarExecutor"
	oldBundleID = "com.cai.menu-bar-executor"
)

// statusPillTheme 收束状态药丸的四件结伴样式，避免在成功/失败分支里重复切换。
type statusPillTheme struct {
	pill, dot, text, icon s.Attr
}

func pillThemeFor(failed bool) statusPillTheme {
	if failed {
		return statusPillThemeErr
	}
	return statusPillThemeOk
}

// copyToClipboard 抽成包级变量，便于测试拦截自动执行状态药丸的复制行为。
var copyToClipboard = func(text string) {
	_ = mygo.Clipboard.Write(transfer.TextData(text))
}

type autoState struct {
	Loading bool
	Text    string // 行内显示的截断文本
	Full    string // 完整输出，点状态复制用，不截断
	Failed  bool
}

type app struct {
	panel *mygo.Window
	tray  *mygo.Tray
	// shortcut 是用户想用的呼出键（意图），registered 是实际注册成功的键；
	// 录制期间 registered 会被清空，两者短暂不一致。
	shortcut   string
	registered string
	quitting   atomic.Bool
	tabToList  bool

	settingsPath        string
	historyPath         string
	shortcutPath        string
	windowStates        *windowStates
	panelHeight         int
	panelAutoHeight     bool
	settings            config.Settings
	settingsMod         atomic.Int64 // settings.json 的 mtime（UnixNano）；后台 goroutine 也要读
	settingsErr         error
	settingsUI          *settingsUI
	previousInputSource string
	history             *history.Store

	query   *ui.Signal[string]
	model   *ui.Signal[palette.Model]
	sel     *ui.Signal[string]
	auto    *ui.Signal[map[string]autoState]
	handles map[string]*runner.Handle

	// rebuiltQuery 是上次 rebuild 时用的查询。列表会按「原来顶部那一项」保持
	// 滚动位置，所以结果集变了要判断是不是用户改了查询：只有查询变了才回到
	// 第一行，配置重载这类重建不动用户的滚动位置。
	rebuiltQuery string

	input ui.Element
	field *ui.TextInputElement
	list  *ui.ListElement[palette.Item, string]
}

var startTime = time.Now()

func main() {
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	// 自更新交给 updater 插件：检查、下载、替换、重启都在它里面。
	mygo.Use(updater.Plugin)
	a := &app{
		query:   ui.NewSignal(""),
		model:   ui.NewSignalFunc(palette.Model{}, modelEqual),
		sel:     ui.NewSignal(""),
		auto:    ui.NewSignalFunc(map[string]autoState{}, maps.Equal),
		handles: map[string]*runner.Handle{},
	}
	dir := configDir()
	a.settingsPath = filepath.Join(dir, "settings.json")
	a.historyPath = filepath.Join(dir, "history.json")
	a.shortcutPath = shortcutPathFor(a.settingsPath)
	// 窗口几何也放配置目录：面板隐藏时就能落盘，MBE_CONFIG_DIR 一并隔离。
	// 必须在第一个带 StateKey 的窗口创建之前设好，框架只在首建时读一次。
	a.windowStates = newWindowStates(filepath.Join(dir, "window-state.json"))
	mygo.App.SetWindowStateStore(a.windowStates)
	mygo.App.SetName(appName)
	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	mygo.App.OnWindowAllClosed(func() {})
	mygo.App.OnSecondInstance(func(args []string, _ string) {
		// 便于脚本/自动化：--settings / --history 直接打开命令库对应分区。
		for _, arg := range args {
			switch arg {
			case "--settings":
				a.openSettingsSection("commands")
				return
			case "--history":
				a.openSettingsSection("history")
				return
			case "--toggle":
				a.toggle()
				return
			}
		}
		a.toggle()
	})
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) { a.quitting.Store(true) })
	mygo.App.OnQuitCanceled(func() { a.quitting.Store(false) })
	mygo.App.OnNotificationClick(func(id string) {
		log.Printf("通知点击: %s", id)
		// 只有执行通知带历史记录 ID；其余通知点了不理。
		if recordID, ok := historyIDFromNotification(id); ok {
			a.openHistoryRecord(recordID)
		}
	})
	mygo.App.WhenReady(a.ready)
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

// configDir 是配置目录，测试和灰度用 MBE_CONFIG_DIR 指到别处。
// updater 的 updater.json 不在 settings.json 里：插件按 mygo 的用户数据目录
// （~/Library/Application Support/<app>）存它，所以这里一并指过去，否则测试跑
// 一次就会在真实配置留下痕迹。
func configDir() string {
	dir := config.DefaultDir()
	if v := os.Getenv("MBE_CONFIG_DIR"); v != "" {
		dir = v
		mygo.App.SetPath(mygo.PathUserData, v)
	}
	return dir
}

func (a *app) ready() {
	defer func() { log.Printf("ready in %dms", time.Since(startTime).Milliseconds()) }()
	_, statErr := os.Stat(a.settingsPath)
	firstRun := os.IsNotExist(statErr)
	a.loadSettings()
	a.history = history.Open(a.historyPath)
	a.reconcileLaunchAtLogin()
	go runner.LoginEnvironment() // 预热 login shell 环境

	// 面板几何（位置+尺寸）归 StateKey 管，这里只给首次启动的默认尺寸。是否
	// 按内容自适应高度的依据是旧的 paletteResized：拖过尺寸的用户不能被
	// fitPanelHeight 把高度改回去，没拖过的用户则继续跟着内容长。
	a.panelHeight = panelHeight
	a.panelAutoHeight = !a.settings.PaletteResized
	a.panel = mygo.NewWindow(mygo.WindowOptions{
		Title:        appName,
		Panel:        true,
		Hidden:       true,
		Frameless:    true,
		Vibrancy:     mygo.VibrancyGlass,
		VibrancyTint: "light-dark(rgba(250, 251, 253, 0.52), rgba(24, 26, 33, 0.56))",
		CornerRadius: 16,
		// StateKey 让 mygo 记住面板的位置和用户拖出来的尺寸：移动/改尺寸静置
		// 300ms 后捕获，窗口关闭与应用退出时写进 window-state.json；屏幕换了
		// 或位置已不可见时按屏幕工作区适配或回退居中。下面这些尺寸只是首次
		// 启动（没有记录）时的默认值。
		StateKey:  paletteStateKey,
		Width:     panelWidth,
		Height:    a.panelHeight,
		MinWidth:  minWidth,
		MinHeight: minHeight,
		MaxWidth:  maxWidth,
		MaxHeight: maxHeight,
		Content:   ui.View(a.view),
		Opacity:   1,
	})
	a.panel.OnClose(func(e *mygo.CloseEvent) {
		if a.quitting.Load() {
			return
		}
		e.PreventDefault()
		a.hide()
	})
	a.panel.OnBlur(func() { a.hide() })
	// 用户拖过窗口边缘后，停止按内容自适应，多出来的高度留给列表；尺寸本身
	// 由 StateKey 记在 window-state.json，这里只同步内存里的当前高度，并把
	// 「拖过尺寸」这一位落盘——不落盘的话下次启动又会自适应回内容高度。
	a.panel.OnResize(func() {
		_, h := a.panel.Size()
		if h != a.panelHeight {
			a.panelAutoHeight = false
			a.panelHeight = h
			a.setPanelResized(true)
		}
	})

	a.setUpTray()
	a.registerShortcut()
	go a.watchSettings()
	a.migrateUpdatePreferences()
	// 菜单栏应用没有窗口：得自己告诉 updater 这次启动是好的，
	// 否则它会把刚装上的新版当成崩溃回滚。有窗口的应用靠首帧确认。
	mygo.Updater.ConfirmStart()
	if firstRun {
		// 首次启动：没有配置文件时直接打开设置，替代旧版引导页。
		a.openSettings()
	}
}

func (a *app) loadSettings() {
	settings, err := config.LoadSettings(a.settingsPath)
	if err != nil {
		log.Printf("配置加载失败: %v", err)
		settings = config.DefaultSettings()
	}
	a.settings = settings
	a.settingsErr = err
	if info, err := os.Stat(a.settingsPath); err == nil {
		a.setSettingsMod(info.ModTime())
	}
}

func modelEqual(x, y palette.Model) bool {
	return x.SelectedIndex == y.SelectedIndex && slices.EqualFunc(x.Items, y.Items, func(a, b palette.Item) bool {
		return itemKey(a) == itemKey(b)
	})
}

// rebuild 按当前查询重建列表模型。
func (a *app) rebuild() {
	q := a.query.Peek()
	// 列表会按「原来顶部那一项」保持位置：搜索把某一组的命令顶到第一行，清空后
	// 视图就停在那组的组头上，开头几行看不见了。所以查询变了就从第一行走起；
	// 查询没变的重建（配置重载、命令库保存）不动用户的滚动位置。
	queryChanged := q != a.rebuiltQuery
	a.rebuiltQuery = q

	match := search.Prepare(q).Matches
	visibility := palette.GroupVisibility{
		HiddenGroups:  a.settings.HiddenGroups,
		HideUngrouped: a.settings.HideUngrouped,
	}
	m := palette.Derive(a.settings.Commands, match, a.settings.GroupOrder, visibility, 0)
	a.model.Set(m)
	a.sel.Set(selectedKey(m))
	if queryChanged && a.list != nil {
		a.list.ScrollTo(0, 0)
	}
	a.fitPanelHeight(m.Items)
}

// selectedKey 是列表当前选中行的身份键。键必须取自模型里的那一项：它带着
// 展示编号（⌘1–⌘9），而 itemKey 把这个编号编进键里，用裸 Item 造出来的键
// 永远对不上行 key，界面上就不会有任何一行显示为选中。
func selectedKey(m palette.Model) string {
	if m.SelectedIndex < 0 || m.SelectedIndex >= len(m.Items) {
		return ""
	}
	return itemKey(m.Items[m.SelectedIndex])
}

// panelHeightFor 按内容算面板高度：固定 56（头部 54 + 边框 2）+ 列表上下内边距 16
// + 行高（首组头 24、后续组头 36、命令行 38 + 2pt 间距），列表上限 420，面板下限 250。
func panelHeightFor(items []palette.Item) int {
	const (
		fixed = 56
		rowH  = 40
	)
	listH := 16
	if len(items) == 0 {
		listH = 210
	} else {
		for i, it := range items {
			if it.IsCommand() {
				listH += rowH
			} else if i == 0 {
				listH += 24
			} else {
				listH += 36
			}
		}
	}
	if listH > 420 {
		listH = 420
	}
	h := fixed + listH
	if h < minHeight {
		h = minHeight
	}
	return h
}

// fitPanelHeight 把算好的高度落到面板窗口上。
func (a *app) fitPanelHeight(items []palette.Item) {
	if a.panel == nil || !a.panelAutoHeight {
		return
	}
	h := panelHeightFor(items)
	// 不能在 UI 线程调用 Size()（内部同步调度会自锁）：高度自己记，
	// 宽度读窗口当前值，避免把用户拉伸过的宽度重置回默认。
	if a.panelHeight != h {
		a.panelHeight = h
		go func() {
			w := panelWidth
			if b := a.panel.Bounds(); b.Width > 0 {
				w = b.Width
			}
			a.panel.SetSize(w, h)
		}()
	}
}

func (a *app) view() {
	c := ui.Current()
	c.Root().Style(s.Dynamic(func() s.Attr {
		if c.Vibrancy().Get() {
			return s.Background(s.Transparent)
		}
		return s.Attr{}
	}))

	ui.WatchFunc(a.query.Get, func(string, string) { a.rebuild() }, func(x, y string) bool { return x == y })

	ui.Shortcut(0, ui.KeyEscape, func() {
		if a.query.Peek() != "" {
			a.query.Set("")
			return
		}
		a.hide()
	})
	ui.Shortcut(0, ui.KeyDown, func() { a.move(1) })
	ui.Shortcut(0, ui.KeyUp, func() { a.move(-1) })
	ui.Shortcut(0, ui.KeyEnter, func() {
		if composing(a.field) {
			return
		}
		a.executeSelected()
	})
	ui.Shortcut(0, ui.KeyTab, func() {
		// 旧版 Tab / Shift-Tab 在搜索框与结果之间移动焦点。
		if a.tabToList {
			a.tabToList = false
			a.field.Focus()
			return
		}
		// 没有结果时列表不存在，焦点留在搜索框。
		if a.list == nil {
			return
		}
		a.tabToList = true
		a.list.Focus()
	})
	ui.Shortcut(ui.Cmd, ui.KeyQ, mygo.App.Quit)
	ui.Shortcut(ui.Cmd, ui.KeyComma, func() {
		if composing(a.field) {
			return
		}
		a.openLibraryWindow()
	})
	// 旧版面板只有 ⌘1–⌘9、⌘E、⌘,、Esc 与 Tab；⌘R/⌘H 不注册（重载走托盘菜单）。
	ui.Shortcut(ui.Cmd, ui.KeyE, func() {
		if composing(a.field) {
			return
		}
		a.openLibrarySelected()
	})
	for n, key := range digitKeys {
		n, key := n+1, key
		ui.Shortcut(ui.Cmd, key, func() {
			if composing(a.field) {
				return
			}
			a.execute(a.model.Peek().CommandAtQuickSelect(n))
		})
	}

	copiedID := ui.NewSignal("")
	// 分类行不走粘性段头（避免在液态玻璃上叠出实底横条）：列表获焦后用方向键
	// 走到 "h:..." 时按移动方向自动越过分组头，走到普通命令行时同步 model 选中下标。
	ui.Watch(a.sel.Get, func(cur, _ string) {
		m := a.model.Peek()
		if cur == "" || cur == selectedKey(m) {
			return
		}
		idx := -1
		for i, it := range m.Items {
			if itemKey(it) == cur {
				idx = i
				break
			}
		}
		if idx < 0 {
			return
		}
		if m.Items[idx].IsCommand() {
			a.model.Set(m.UpdatingSelectedIndex(idx))
			return
		}
		if idx > m.SelectedIndex {
			if next, ok := m.MovedDown(); ok {
				a.model.Set(next)
				a.sel.Set(selectedKey(next))
				return
			}
		} else {
			if next, ok := m.MovedUp(); ok {
				a.model.Set(next)
				a.sel.Set(selectedKey(next))
				return
			}
		}
		a.sel.Set(selectedKey(m))
	})
	pageSurface := s.Dynamic(func() s.Attr {
		if c.Vibrancy().Get() {
			// 原生 Liquid Glass 上叠一层柔和磨砂薄幕：保住折射与高光边，同时压住底层窗口干扰。
			return s.Of(s.Background(colPanelGlass), s.BorderWidth(0))
		}
		return s.Of(
			s.Background(colPanelSurface),
			s.BorderWidth(1), s.BorderColor(colPanelBorder),
			s.Shadow(s.BoxShadow{Y: 1, Color: colPanelRim, Inset: true}),
		)
	})
	headerBg := s.Dynamic(func() s.Attr {
		if c.Vibrancy().Get() {
			return s.Background(colPanelHeaderGlass)
		}
		return s.Background(colPanelHeader)
	})

	ui.Column().Style(page, pageSurface).DragWindow().Children(func() {
		ui.Row().Style(header, headerBg).DragWindow().Children(func() {
			// 放大镜和清空按钮都由框架画（SearchField 自带），起始内边距
			// 28 是为放大镜留的，所以 input 里不要再压左侧内边距。
			t := ui.SearchField(a.query).
				Placeholder("搜索命令名称或拼音").
				OnSubmit(a.executeSelected)
			t.Label("搜索命令")
			a.field = t
			a.input = t.Style(input)
		})
		ui.Box().Style(results).Children(func() {
			items := ui.NewMemoFunc(func() []palette.Item { return a.model.Get().Items }, itemsEqual)
			// 列表与空态二选一。列表也在 Grow，同时挂着就会先吃掉剩余空间、把
			// 空态挤到底部；所以结果为空时把它整个摘下来，让空态独占并居中。
			ui.Show(func() bool { return len(items.Get()) > 0 }, func() {
				a.list = ui.List(items, itemKey, func(it palette.Item, r ui.ListRow) {
					a.row(it, r, copiedID)
				}).
					Select(a.sel).
					KeepAccent().
					SelectionColor(s.Transparent).
					RowStyle(rowStyle).
					OnActivate(func(it palette.Item) {
						if it.IsCommand() {
							a.execute(it.Command)
						}
					}).
					Style(listStyle)
			})
			ui.Show(func() bool { return len(items.Get()) == 0 }, func() {
				a.list = nil
				a.emptyState()
			})
		})
	})

}

// emptyState 对应旧版三种空态：有搜索词 / 全部隐藏 / 还没有命令。
func (a *app) emptyState() {
	searching := strings.TrimSpace(a.query.Peek()) != ""
	hasAny := len(a.settings.Commands) > 0
	allHidden := !searching && hasAny
	icon := iconTerminal
	title, desc, action := "还没有命令", "添加一条常用命令，随时呼出执行。", "添加命令"
	switch {
	case searching:
		icon = iconSearch
		title, desc, action = "没有匹配的命令", "试试其他名称，或清空搜索。", "清空搜索"
	case allHidden:
		// 隐藏命令只能在命令库里恢复（设置页没有显隐控件），文案与去向都对齐旧版。
		icon = iconEyeOff
		title, desc, action = "所有命令均已隐藏", "可在命令库中恢复显示分组或命令，隐藏的自动执行命令不会运行。", "打开命令库"
	}
	onClick := func() {
		switch {
		case searching:
			a.query.Set("")
		case allHidden:
			a.openCommandLibrary()
		default:
			a.openCommandLibrary()
			if a.settingsUI != nil {
				a.settingsUI.addCommand()
			}
		}
	}
	ui.Column().Style(emptyBox).Children(func() {
		ui.Box().Style(emptyIconWell).Children(func() {
			ui.Icon(icon).Style(emptyGlyph)
		})
		ui.Text(title).Style(emptyTitle)
		ui.Text(desc).Style(emptyDesc)
		if !searching && !allHidden {
			ui.PrimaryButton(action).OnClick(onClick)
		} else {
			ui.Button(action).OnClick(onClick)
		}
	})
}

// nameRuns 渲染命中高亮：把名称按命中区间拆成多段文本，选中态字重随行选择响应式更新。
func (a *app) nameRuns(commandName string, selected func() bool) {
	base := s.Dynamic(func() s.Attr {
		if selected() {
			return selName
		}
		return name
	})
	q := strings.TrimSpace(a.query.Peek())
	if q == "" {
		ui.Text(commandName).Style(base)
		return
	}
	ranges := search.Prepare(q).Ranges(commandName)
	runes := []rune(commandName)
	if len(ranges) == 0 || len(runes) == 0 {
		ui.Text(commandName).Style(base)
		return
	}
	ui.Row().Style(nameRow).Children(func() {
		last := 0
		for _, r := range ranges {
			start, end := r[0], r[1]
			if start < last {
				start = last
			}
			if end > len(runes) {
				end = len(runes)
			}
			if start > last {
				ui.Text(string(runes[last:start])).Style(base)
			}
			if end > start {
				ui.Text(string(runes[start:end])).Style(nameHit)
			}
			last = end
		}
		if last < len(runes) {
			ui.Text(string(runes[last:])).Style(base)
		}
	})
}

func (a *app) row(it palette.Item, r ui.ListRow, copiedID *ui.Signal[string]) {
	c := ui.Current()
	if !it.IsCommand() {
		isFirst := func() bool {
			items := a.model.Get().Items
			return len(items) > 0 && !items[0].IsCommand() && items[0].Header == it.Header
		}
		// 分类行背景完全透明，点击由内层空回调配合 KeepFocus 吸收，不抢搜索框焦点也不改列表选中。
		ui.Row().KeepFocus().OnClick(func() {}).Style(s.Dynamic(func() s.Attr {
			if isFirst() {
				return groupHeaderFirst
			}
			return groupHeaderRow
		})).Children(func() {
			ui.Text(it.Header).Style(groupHeaderText)
		})
		return
	}
	cmd := it.Command
	hovered := ui.NewSignal(false)
	ui.Row().Style(s.Dynamic(func() s.Attr {
		if r.Selected() {
			return rowSelected
		}
		if hovered.Get() {
			return rowHover
		}
		return row
	})).OnHover(func(in bool) { hovered.Set(in) }).Children(func() {
		// 点击要挂在整行（列表的行节点）上，不能只挂名字那一层：名字文字只有
		// 十几点高，行本身 38 点高、左右还有内边距，点在留白处只会选中这一行
		// 而不会执行，表现就是「点了没反应」。mygo 点击不冒泡，点右侧药丸按钮不会触发这里。
		r.Element().OnClick(func() { a.execute(cmd) })
		// 命令名按内容占位并在空间紧张时收缩，把剩余宽度全部留给右侧执行结果。
		ui.Row().Style(nameWrap).Children(func() {
			a.nameRuns(cmd.Name, r.Selected)
		})
		ui.Spacer()
		ui.Row().Style(rowRight).Children(func() {
			// 状态是命令开始执行之后才有的：行早就挂好了，所以这里必须用
			// 响应式的 ui.Show 自己挂上/收起，每次读状态都重新取。
			stateOf := func() autoState { return a.auto.Get()[cmd.ID] }
			themeOf := func() statusPillTheme { return pillThemeFor(stateOf().Failed) }
			ui.Show(func() bool {
				st := stateOf()
				return st.Loading || st.Text != ""
			}, func() {
				ui.Show(func() bool { return stateOf().Loading }, func() {
					ui.Row().Style(statusPillRun).Children(func() {
						ui.Spinner().Label("正在执行").Style(statusSpinner)
						ui.Text("执行中…").Style(statusTextRun)
					})
				}, func() {
					ui.Show(func() bool { return stateOf().Full != "" }, func() {
						copied := func() bool { return copiedID.Get() == cmd.ID }
						iconStyle := s.Dynamic(func() s.Attr { return themeOf().icon })
						// KeepFocus 让点击复制不抢走搜索框焦点，按回车仍执行选中命令。
						ui.ButtonBase().Label("复制输出").KeepFocus().Style(s.Dynamic(func() s.Attr {
							return themeOf().pill
						})).OnClick(func() {
							st := stateOf()
							if st.Full == "" {
								return
							}
							copyToClipboard(st.Full)
							copiedID.Set(cmd.ID)
							time.AfterFunc(1500*time.Millisecond, func() {
								a.applyOnMain(func() {
									if copiedID.Peek() == cmd.ID {
										copiedID.Set("")
									}
								})
							})
						}).Children(func() {
							ui.Box().Style(s.Dynamic(func() s.Attr { return themeOf().dot }))
							ui.Text(func() string {
								if copied() {
									return "已复制"
								}
								return stateOf().Text
							}).Style(s.Dynamic(func() s.Attr { return themeOf().text }))
							ui.Show(copied, func() {
								ui.Icon(iconCheck).Style(iconStyle)
							}, func() {
								ui.Icon(iconCopy).Style(iconStyle)
							})
						})
					}, func() {
						// 成功但无输出：纯信息胶囊，无复制动作。
						ui.Row().Style(statusPillRun).Children(func() {
							ui.Text(func() string { return stateOf().Text }).Style(statusTextRun)
						})
					})
				})
			})
			// ⌘ 角标要跟着修饰键出现/收起：仅在按住 ⌘ 且编号在 1–9 内时显示。
			ui.Show(func() bool { return c.Modifiers()&ui.Cmd != 0 && it.DisplayIndex <= 9 }, func() {
				ui.Box().Style(s.Dynamic(func() s.Attr {
					if r.Selected() {
						return badgeBoxSelected
					}
					return badgeBox
				})).Children(func() {
					ui.Text(fmt.Sprintf("⌘%d", it.DisplayIndex)).Style(s.Dynamic(func() s.Attr {
						if r.Selected() {
							return badgeSelected
						}
						return badge
					}))
				})
			})
		})
	})
}

func (a *app) move(by int) {
	m := a.model.Peek()
	var next palette.Model
	var ok bool
	if by > 0 {
		next, ok = m.MovedDown()
	} else {
		next, ok = m.MovedUp()
	}
	if !ok {
		return
	}
	a.model.Set(next)
	a.sel.Set(selectedKey(next))
	if idx := next.SelectedIndex; idx >= 0 && a.list != nil {
		a.list.ScrollTo(idx, 0)
	}
}

func (a *app) executeSelected() {
	if composing(a.field) {
		return
	}
	a.execute(a.model.Peek().SelectedCommand())
}

// execute 由用户触发：执行、落历史、发通知，然后关闭面板。
func (a *app) execute(cmd *config.Command) {
	if cmd == nil {
		return
	}
	a.hide()
	a.run(cmd, true)
}

// run 执行命令；userInitiated 决定是否落历史与通知（旧版 sideEffects 规则）。
func (a *app) run(cmd *config.Command, userInitiated bool) {
	timeout := runner.DefaultTimeout
	var dir string
	if cmd.WorkingDirectory != nil && strings.TrimSpace(*cmd.WorkingDirectory) != "" {
		dir = *cmd.WorkingDirectory
	}
	runner.Run(runner.Command{
		Command:          cmd.Command,
		WorkingDirectory: dir,
		DirectExecution:  cmd.DirectExecution,
		Timeout:          timeout,
		MaxOutputBytes:   runner.DefaultMaxOutputBytes,
	}, func(o runner.Outcome) {
		var record history.Record
		if userInitiated {
			record = a.history.Add(history.Record{
				CommandName:      cmd.Name,
				CommandText:      cmd.Command,
				Success:          o.Success,
				Output:           o.Output,
				Failure:          o.Failure,
				WorkingDirectory: dir,
				DirectExecution:  cmd.DirectExecution,
			})
		}
		if userInitiated && cmd.Notification {
			a.notify(cmd, o, record.ID)
		}
	})
}

func (a *app) notify(cmd *config.Command, o runner.Outcome, recordID string) {
	if !mygo.NotificationsSupported() {
		return
	}
	opts := mygo.NotificationOptions{
		Title:    appName,
		Subtitle: "命令: " + cmd.Name,
		ID:       "history:" + recordID,
	}
	if o.Success {
		if out := strings.TrimSpace(o.Output); out != "" {
			opts.Body = "输出: " + truncateRunes(out, 100)
		}
	} else {
		errText := strings.TrimSpace(o.Failure)
		if errText == "" {
			errText = fmt.Sprintf("退出码 %d", o.ExitCode)
		}
		body := "错误: " + truncateRunes(errText, 100)
		if out := strings.TrimSpace(o.Output); out != "" && out != errText {
			body += "\n输出: " + truncateRunes(out, 100)
		}
		opts.Body = body
	}
	if opts.ID == "" {
		opts.ID = fmt.Sprintf("exec-%d", time.Now().UnixNano())
	}
	mygo.NewNotification(opts).Show()
}

// historyIDFromNotification 取执行通知里的历史记录 ID。
// 点执行通知必须拿到那个 ID，只按前缀打开历史分区会停在空白详情上。
func historyIDFromNotification(id string) (string, bool) {
	recordID, ok := strings.CutPrefix(id, "history:")
	if !ok {
		return "", false
	}
	return recordID, true
}

// runAutoCommands 在面板打开后的下一轮 runloop 执行 autoExecute 命令（旧版行为）。
func (a *app) runAutoCommands() {
	items := a.model.Peek().Items
	a.auto.Set(map[string]autoState{})
	for _, it := range items {
		if !it.IsCommand() || !it.Command.AutoExecute {
			continue
		}
		cmd := it.Command
		id := cmd.ID
		next := maps.Clone(a.auto.Peek())
		next[id] = autoState{Loading: true}
		a.auto.Set(next)
		handle := runner.Run(runner.Command{
			Command:          cmd.Command,
			WorkingDirectory: deref(cmd.WorkingDirectory),
			DirectExecution:  cmd.DirectExecution,
			Timeout:          runner.DefaultTimeout,
			MaxOutputBytes:   runner.DefaultMaxOutputBytes,
		}, func(o runner.Outcome) {
			a.panel.Update(func() {
				current := a.auto.Peek()
				if _, ok := current[id]; !ok {
					return
				}
				next := map[string]autoState{}
				for k, v := range current {
					next[k] = v
				}
				next[id] = autoStateFor(o)
				a.auto.Set(next)
			})
		})
		a.handles[id] = handle
	}
}

// autoStateFor 把执行结果转成行内状态：Text 是行内显示的截断文本，
// Full 是完整文本（点状态复制时用），失败时优先显示失败原因。
func autoStateFor(o runner.Outcome) autoState {
	text := strings.TrimSpace(o.Output)
	if o.Success {
		if text == "" {
			// 成功但没有输出（true、mkdir -p 之类）：行内给占位文案，
			// 否则 Text 为空会让整块状态不渲染，用户以为命令没执行。
			// 占位文案不进剪贴板，Full 保持空。
			return autoState{Text: "无输出"}
		}
		return autoState{Text: truncateRunes(text, 160), Full: text}
	}
	reason := strings.TrimSpace(o.Failure)
	if reason == "" {
		reason = "执行失败"
	}
	return autoState{Text: truncateRunes(reason, 160), Full: reason, Failed: true}
}

func (a *app) cancelAutoCommands() {
	for id, handle := range a.handles {
		handle.Cancel()
		delete(a.handles, id)
	}
}

func (a *app) show() {
	start := time.Now()
	a.reloadSettingsIfChanged()
	a.query.Set("")
	a.rebuild()
	a.auto.Set(map[string]autoState{})
	a.cancelAutoCommands()
	a.switchInputSource()
	a.panel.Show()
	// 设置窗口开着时，普通窗口会盖住非激活面板；显式聚焦面板，确保它浮到最前。
	a.panel.Focus()
	a.focusInput()
	// 定时器跑在后台 goroutine，而 ui.Element.Focus 只允许在 UI 线程调用。
	for _, delay := range []time.Duration{120 * time.Millisecond, 400 * time.Millisecond} {
		time.AfterFunc(delay, func() { a.onMain(a.focusInput) })
	}
	time.AfterFunc(30*time.Millisecond, func() {
		// 定时器跑在后台 goroutine：自动执行会改 a.auto / a.handles，必须回 UI 线程。
		a.onMain(func() {
			if panelVisible(a) {
				a.runAutoCommands()
			}
		})
	})
	log.Printf("panel shown in %dms", time.Since(start).Milliseconds())
}

// inputSourceCurrent / inputSourceSelect 是真实现（Carbon TIS）的入口，留成变量是为了
// 单测能换成假的：go test 里没有输入法可切，能验的只有「什么时候切、切到哪个」。
// 跟 registerGlobalShortcut 是同一套做法。
var (
	inputSourceCurrent = inputsource.Current
	inputSourceSelect  = inputsource.Select
)

// 面板隐藏到焦点真的交回上一个应用之间有几十毫秒空档，太早切输入法一样会被
// 那个应用自己的输入源盖掉，所以延一小段再切（跟 focusInput 的重试同量级）。
// 留成变量是为了单测不用真等。
var inputSourceRestoreDelay = 120 * time.Millisecond

// panelVisible 单独抽成变量，好让「面板是否还开着」在单测里可以替换：
// 真正的 mygo 窗口要跑在 app runloop 里，go test 造不出来。
var panelVisible = func(a *app) bool { return a.panel != nil && a.panel.IsVisible() }

// switchInputSource 呼出时切到配置的输入法并记住原输入法（旧版行为）。
func (a *app) switchInputSource() {
	if a.settings.DefaultInputSource == nil || *a.settings.DefaultInputSource == "" {
		return
	}
	want := *a.settings.DefaultInputSource
	cur := inputSourceCurrent()
	if cur == want {
		return
	}
	if a.previousInputSource == "" {
		a.previousInputSource = cur
	}
	selectInputSource(want, "切换")
}

// restoreInputSourceAfter 在面板隐藏之后把输入法切回呼出前的那个。
//
// 顺序是关键：面板还占着焦点时切输入源，系统会把这次切换记在本进程名下，等焦点
// 交回用户上一个应用时又被它的输入源盖掉，表现出来的就是「关了面板输入法没变」。
// 所以先 hideWindow 再切，而且切的那一下还要延后到焦点真的交回去之后。
func (a *app) restoreInputSourceAfter(hideWindow func()) {
	hideWindow()
	prev := a.previousInputSource
	if prev == "" {
		return
	}
	a.previousInputSource = ""
	time.AfterFunc(inputSourceRestoreDelay, func() {
		a.applyOnMain(func() { a.applyInputSourceRestore(prev) })
	})
}

// applyInputSourceRestore 是延时到点后的那一步：面板已经关掉才真的切回去。
// 期间又把面板叫出来时不能切：那会把刚切好的默认输入法盖掉，原输入法留着，
// 等下一次关面板再恢复。
func (a *app) applyInputSourceRestore(prev string) {
	if panelVisible(a) {
		if a.previousInputSource == "" {
			a.previousInputSource = prev
		}
		return
	}
	selectInputSource(prev, "恢复")
}

// selectInputSource 切到输入源 id，action 是日志里的动作名（切换 / 恢复）。
// 切不过去只记日志：输入法不该拖累面板的开与关。
func selectInputSource(id, action string) {
	if inputSourceCurrent() == id {
		return
	}
	if err := inputSourceSelect(id); err != nil {
		log.Printf("%s输入法失败: %v", action, err)
	}
}

func (a *app) focusInput() {
	if panelVisible(a) {
		a.input.Focus()
	}
}

func (a *app) toggle() {
	if panelVisible(a) {
		a.hide()
	} else {
		a.show()
	}
}

func (a *app) hide() {
	if !panelVisible(a) {
		return
	}
	a.cancelAutoCommands()
	// 面板是隐藏而非关闭，框架要等退出才保存窗口几何：这里直接落盘，
	// 强杀或崩溃也不会丢位置。
	if a.windowStates != nil {
		if err := a.windowStates.remember(paletteStateKey, a.panel.Bounds()); err != nil {
			log.Printf("保存面板位置失败: %v", err)
		}
	}
	// 输入法必须在窗口隐藏之后恢复，顺序的理由见 restoreInputSourceAfter。
	a.restoreInputSourceAfter(a.panel.Hide)
}

// applyOnMain 是「有面板就走 UI 线程，没面板就直接执行」的 onMain：
// 单测里 a.panel 是 nil，onMain 会把回调丢掉，延时的输入法恢复就无从验证。
func (a *app) applyOnMain(fn func()) {
	if a.panel == nil {
		fn()
		return
	}
	a.onMain(fn)
}

// setPanelResized 记下「用户拖过面板尺寸」这一位：面板默认按内容自适应高度，
// 拖过之后必须停掉自适应，否则下次启动 fitPanelHeight 会盖掉用户设的高度。
// 只记这一位，不记尺寸——几何归 window-state.json，记两处就成了两份真相。
func (a *app) setPanelResized(resized bool) {
	if a.settings.PaletteResized == resized || a.settingsErr != nil {
		return
	}
	// 写盘前先按 mtime 重读：面板开着时用户可能手改了 settings.json，
	// 直接拿内存里的旧快照保存会把外部修改覆盖掉。
	a.reloadSettingsIfChanged()
	a.settings.PaletteResized = resized
	// 同步写：异步写用的是调用那一刻的快照，整文件覆盖会追掉命令库刚保存
	// 的内容（例如用户刚点完「保存更改」）。两次写现在都排在 UI 线程上。
	if err := a.saveSettings(a.settings); err != nil {
		log.Printf("保存面板尺寸状态失败: %v", err)
	}
}

// onMain 在 UI 线程执行 fn 并等它返回。面板的 Content 与信号都活在主线程上，
// 后台 goroutine 要读写配置就通过它排队；事件循环已退出时 fn 会被丢弃，
// 因此用超时兜底，避免退出过程中调用方永久阻塞。
func (a *app) onMain(fn func()) {
	if a.panel == nil {
		return
	}
	done := make(chan struct{})
	a.panel.Update(func() {
		defer close(done)
		fn()
	})
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		log.Printf("等待 UI 线程超时")
	}
}

// settingsModChanged 报告磁盘上的 settings.json 是否与记录的 mtime 不同。
// 后台 goroutine 也会调用，所以 mtime 用原子值保存。
func (a *app) settingsModChanged(info os.FileInfo) bool {
	return a.settingsMod.Load() != info.ModTime().UnixNano()
}

func (a *app) setSettingsMod(t time.Time) {
	a.settingsMod.Store(t.UnixNano())
}

// saveSettings 统一写盘入口：配置解析失败时拒绝写回，
// 避免在读不出用户配置的情况下用默认值覆盖原文件。
func (a *app) saveSettings(st config.Settings) error {
	if a.settingsErr != nil {
		return fmt.Errorf("配置文件无法解析，已停止写回以保护原文件")
	}
	if err := config.SaveSettings(a.settingsPath, st); err != nil {
		return err
	}
	if info, err := os.Stat(a.settingsPath); err == nil {
		a.setSettingsMod(info.ModTime())
	}
	return nil
}

// watchSettings 每 300ms 检查 settings.json 的 mtime，外部编辑器保存后自动生效。
// 后台 goroutine 只做 Stat，读到变化再把重载整体交给 UI 线程：
// a.settings 与它派生的信号都归 UI 线程所有，跨线程读写在 -race 下必然报冲突。
func (a *app) watchSettings() {
	t := time.NewTicker(300 * time.Millisecond)
	defer t.Stop()
	for range t.C {
		if a.quitting.Load() {
			return
		}
		info, err := os.Stat(a.settingsPath)
		if err != nil || !a.settingsModChanged(info) {
			continue
		}
		a.onMain(a.reloadFromDisk)
	}
}

// reloadFromDisk 重载外部编辑后的配置，必须在 UI 线程执行（由 onMain 进入）。
func (a *app) reloadFromDisk() {
	info, err := os.Stat(a.settingsPath)
	if err != nil || !a.settingsModChanged(info) {
		return
	}
	// 命令库里有未保存的编辑时不覆盖，保存/取消后下一次 tick 再重载。
	if su := a.settingsUI; su != nil && su.win != nil && su.win.IsVisible() && su.dirty() {
		return
	}
	a.loadSettings()
	if a.settingsErr != nil {
		return
	}
	log.Printf("外部配置变更，已自动重载")
	if panelVisible(a) {
		a.rebuild()
	}
	if su := a.settingsUI; su != nil && su.win != nil && su.win.IsVisible() {
		// 卡片换成磁盘上的内容，比对基准也要跟着换，否则会被当成未保存的修改。
		su.markSaved()
		su.build()
		su.refreshHistory()
	}
}

func (a *app) reloadSettingsIfChanged() {
	info, err := os.Stat(a.settingsPath)
	if err != nil {
		return
	}
	if !a.settingsModChanged(info) {
		return
	}
	a.loadSettings()
	a.setSettingsMod(info.ModTime())
}

func (a *app) setUpTray() {
	tray, err := mygo.NewTray(mygo.TrayOptions{
		Icon:           trayIconPNG,
		IconIsTemplate: true,
		ToolTip:        appName,
	})
	if err != nil {
		log.Printf("托盘不可用: %v", err)
		return
	}
	a.tray = tray
	tray.OnClick(a.toggle)
	// 右键弹菜单（旧版菜单项去掉「重载设置」：面板每次呼出都会按 mtime 自动重载）。
	// 菜单只在弹出期间安装，保证左键仍呼出面板。
	tray.OnRightClick(func() {
		tray.SetMenu(a.trayMenu())
		defer tray.SetMenu(nil)
		tray.PopUpMenu()
	})
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) {
		if a.tray != nil {
			a.tray.Destroy()
		}
	})
}

// trayMenu 复刻旧版状态栏菜单。
func (a *app) trayMenu() *mygo.Menu {
	click := func(fn func()) func(*mygo.MenuItem, *mygo.Window) {
		return func(*mygo.MenuItem, *mygo.Window) { fn() }
	}
	return mygo.NewMenu([]*mygo.MenuItem{
		{Label: "设置", Accelerator: "CmdOrCtrl+,", Click: click(a.openLibraryWindow)},
		{Label: "执行历史", Accelerator: "CmdOrCtrl+H", Click: click(a.openHistory)},
		mygo.Separator(),
		{Label: "检查更新", Click: click(checkForUpdates)},
		mygo.Separator(),
		{Label: "退出", Accelerator: "CmdOrCtrl+Q", Click: click(func() { mygo.App.Quit() })},
	})
}

// 系统登录项 API 同样抽成包级变量，便于测试替换。
var (
	setOpenAtLogin = mygo.App.SetOpenAtLogin
	openAtLogin    = mygo.App.OpenAtLogin
)

// reconcileLaunchAtLogin 以系统登录项为准回写 settings（旧版 AppDelegate 同样做法）。
// 否则 settings.json 记着 true 而系统里早被用户关掉时，设置页的开关会一直显示为开、
// 再点保存也不会重新注册，等于永远关不掉。
func (a *app) reconcileLaunchAtLogin() {
	actual := openAtLogin()
	if a.settings.LaunchAtLogin == actual {
		return
	}
	st := a.settings
	st.LaunchAtLogin = actual
	if err := a.saveSettings(st); err != nil {
		log.Printf("同步登录项状态失败: %v", err)
		return
	}
	a.settings = st
}

// syncLaunchAtLogin 在保存设置前把「登录时启动」落到系统；失败就返回错误、不落盘，
// 避免配置里留下一个系统上并未生效的值。
func (a *app) syncLaunchAtLogin(want bool) error {
	if want == openAtLogin() {
		return nil
	}
	if err := setOpenAtLogin(want); err != nil {
		return fmt.Errorf("设置登录时启动失败: %w", err)
	}
	return nil
}

func (a *app) registerShortcut() {
	want := a.shortcutOrDefault()
	if want == "" {
		return
	}
	if err := registerGlobalShortcut(want, a.toggle); err != nil {
		log.Printf("注册快捷键 %s 失败: %v", want, err)
		return
	}
	a.shortcut = want
	a.registered = want
}

// shortcutOrDefault 读新版 shortcut.json，其次旧版 UserDefaults；
// 都没有就返回空（旧版本身没有内置默认值）。
func (a *app) shortcutOrDefault() string {
	return a.shortcutToApply()
}

func oldShortcut() string {
	out, err := exec.Command("defaults", "read", oldBundleID, "KeyboardShortcuts_commandPalette").Output()
	if err != nil {
		return ""
	}
	var raw struct {
		CarbonKeyCode   int `json:"carbonKeyCode"`
		CarbonModifiers int `json:"carbonModifiers"`
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(string(out))), &raw); err != nil {
		return ""
	}
	key, ok := carbonKeys[raw.CarbonKeyCode]
	if !ok {
		return ""
	}
	var parts []string
	for _, m := range []struct {
		bit  int
		name string
	}{{256, "Cmd"}, {4096, "Ctrl"}, {2048, "Alt"}, {512, "Shift"}} {
		if raw.CarbonModifiers&m.bit != 0 {
			parts = append(parts, m.name)
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return strings.Join(append(parts, strings.ToUpper(key)), "+")
}

func composing(t *ui.TextInputElement) bool {
	return t != nil && t.Composing()
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// itemKey 是列表行的身份键。mygo 的 List 按 key 复用行视图：只放 ID 的话，
// 命令改名/改内容/换分组后 key 不变，行不会重画（自动重载就会显示旧名字）。
// 所以把展示内容也编进去，内容一变就等于换了一行。
func itemKey(it palette.Item) string {
	if it.IsCommand() {
		c := it.Command
		group := ""
		if c.Group != nil {
			group = *c.Group
		}
		return fmt.Sprintf("c:%s|%s|%s|%s|%t|%t|%t|%t|%d",
			c.ID, c.Name, c.Command, group, c.Notification, c.AutoExecute, c.DirectExecution, c.Hidden, it.DisplayIndex)
	}
	return "h:" + it.Header
}

func itemsEqual(x, y []palette.Item) bool {
	// 只比 itemKey 会漏掉「命令改名/改分组/改选项」这类同 ID 变化，
	// 自动重载后列表会继续显示旧名字。这里连带命令内容一起比。
	return slices.EqualFunc(x, y, func(a, b palette.Item) bool {
		if itemKey(a) != itemKey(b) || a.DisplayIndex != b.DisplayIndex {
			return false
		}
		if a.IsCommand() != b.IsCommand() {
			return false
		}
		if !a.IsCommand() {
			return a.Header == b.Header
		}
		return *a.Command == *b.Command
	})
}

func truncateRunes(s string, limit int) string {
	runes := []rune(s)
	if len(runes) <= limit {
		return s
	}
	return string(runes[:limit])
}

var digitKeys = map[int]ui.Key{0: ui.Key1, 1: ui.Key2, 2: ui.Key3, 3: ui.Key4, 4: ui.Key5, 5: ui.Key6, 6: ui.Key7, 7: ui.Key8, 8: ui.Key9}

var carbonKeys = map[int]string{
	0: "a", 1: "s", 2: "d", 3: "f", 4: "h", 5: "g", 6: "z", 7: "x", 8: "c", 9: "v",
	11: "b", 12: "q", 13: "w", 14: "e", 15: "r", 16: "y", 17: "t",
	18: "1", 19: "2", 20: "3", 21: "4", 22: "6", 23: "5", 24: "=", 25: "9", 26: "7",
	27: "-", 28: "8", 29: "0", 30: "]", 31: "o", 32: "u", 33: "[", 34: "i", 35: "p",
	37: "l", 38: "j", 39: "'", 40: "k", 41: ";", 42: "\\", 43: ",", 44: "/", 45: "n",
	46: "m", 47: ".",
}

var (
	page      = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Overflow(s.Clip), s.Radius(16))
	header    = s.Of(s.Direction(s.Horizontal), s.Padding(0, 16, 0, 16), s.Gap(12), s.Align(s.Center), s.Height(54), s.BorderWidth(0, 0, 1, 0), s.BorderColor(colLine))
	input     = s.Of(s.Grow(1), s.Height(32), s.FontSize(16), s.PaddingRight(26), s.Background(s.Transparent), s.BorderColor(s.Transparent), s.Focused(s.BorderColor(s.Transparent)))
	results   = s.Of(s.Grow(1), s.Height(0), s.Overflow(s.Clip))
	listStyle = s.Of(s.Grow(1), s.Padding(8), s.Background(s.Transparent))
	rowStyle  = s.Of(s.Padding(1, 0))

	// BorderWidth(1) + PaddingLeft(19) = 20pt，相对组头 12pt 精确右移 8pt。
	row = s.Of(
		s.Direction(s.Horizontal), s.Padding(0, 12, 0, 19), s.Gap(10), s.Height(38),
		s.Align(s.Center), s.Radius(8), s.Width(s.Fill),
		s.BorderWidth(1), s.BorderColor(s.Transparent),
	)
	rowSelected = s.Of(
		row,
		s.Background(colSelection),
		s.BorderColor(colSelectionBorder),
		s.Shadow(s.BoxShadow{Y: 1, Color: colPanelRim, Inset: true}),
	)
	rowHover = s.Of(row, s.Background(colRowHover))
	nameWrap = s.Of(s.Align(s.Center), s.Shrink(1), s.MinWidth(84))
	rowRight = s.Of(s.Direction(s.Horizontal), s.Gap(8), s.Align(s.Center), s.Shrink(2), s.MinWidth(0))
	name     = s.Of(s.FontSize(13.5), s.TextColor(colText), s.SingleLine(true))
	selName  = s.Of(s.FontSize(13.5), s.FontWeight(500), s.TextColor(colText), s.SingleLine(true))
	nameHit  = s.Of(s.FontSize(13.5), s.TextColor(colPanelHitText), s.TextBackground(colPanelHitBg), s.FontWeight(600), s.SingleLine(true))
	nameRow  = s.Of(s.Direction(s.Horizontal))

	// 状态药丸不设写死的窄上限：尽量吃满命令名右侧剩余空间，只在整行放不下时收缩省略。
	statusPillBase = s.Of(
		s.Direction(s.Horizontal), s.Gap(6), s.Align(s.Center),
		s.Height(24), s.Padding(0, 8), s.Radius(6), s.BorderWidth(1),
		s.Shrink(1), s.MinWidth(0),
	)
	statusPillOk      = s.Of(statusPillBase, s.Background(colPillOkBg), s.BorderColor(colPillOkBorder))
	statusPillErr     = s.Of(statusPillBase, s.Background(colPillErrBg), s.BorderColor(colPillErrBorder))
	statusPillRun     = s.Of(statusPillBase, s.Background(colPillRunBg), s.BorderColor(colPillRunBorder))
	statusDotOk       = s.Of(s.Width(6), s.Height(6), s.Radius(3), s.Background(colPillOkDot), s.NoShrink(true))
	statusDotErr      = s.Of(s.Width(6), s.Height(6), s.Radius(3), s.Background(colPillErrDot), s.NoShrink(true))
	statusSpinner     = s.Of(s.FontSize(10), s.TextColor(colPillRunText), s.NoShrink(true))
	statusTextOk      = s.Of(s.FontSize(12), s.TextColor(colPillOkText), s.SingleLine(true), s.Shrink(1))
	statusTextErr     = s.Of(s.FontSize(12), s.TextColor(colPillErrText), s.SingleLine(true), s.Shrink(1))
	statusTextRun     = s.Of(s.FontSize(12), s.TextColor(colPillRunText), s.SingleLine(true), s.Shrink(1))
	statusCopyIconOk  = s.Of(s.FontSize(11), s.TextColor(colPillOkText), s.Opacity(0.75), s.NoShrink(true))
	statusCopyIconErr = s.Of(s.FontSize(11), s.TextColor(colPillErrText), s.Opacity(0.75), s.NoShrink(true))

	statusPillThemeOk = statusPillTheme{
		pill: statusPillOk, dot: statusDotOk, text: statusTextOk, icon: statusCopyIconOk,
	}
	statusPillThemeErr = statusPillTheme{
		pill: statusPillErr, dot: statusDotErr, text: statusTextErr, icon: statusCopyIconErr,
	}

	badgeBox         = s.Of(s.Height(20), s.Padding(0, 5), s.Radius(5), s.Align(s.Center), s.Justify(s.Center), s.Background(colKbdBg), s.BorderWidth(1), s.BorderColor(colKbdBorder), s.NoShrink(true))
	badgeBoxSelected = s.Of(s.Height(20), s.Padding(0, 5), s.Radius(5), s.Align(s.Center), s.Justify(s.Center), s.Background(colKbdSelBg), s.BorderWidth(1), s.BorderColor(colKbdSelBorder), s.NoShrink(true))
	badge            = s.Of(s.FontSize(11), s.Font("monospace"), s.FontWeight(500), s.TextColor(colKbdText))
	badgeSelected    = s.Of(s.FontSize(11), s.Font("monospace"), s.FontWeight(500), s.TextColor(colKbdSelText))

	// 分组标题（方案 2 · 纯排版强层级）：上松下紧（次组上距 16pt、下距 2pt 贴近本组命令）、
	// 淡钴蓝小字号 + 宽字距；组内命令行左内距 20pt 形成 8pt 阶梯缩进，不靠横线和数字一眼区分。
	groupHeaderFirst = s.Of(s.Direction(s.Horizontal), s.Padding(4, 12, 2, 12), s.Height(22), s.Align(s.End), s.Width(s.Fill), s.Background(s.Transparent))
	groupHeaderRow   = s.Of(s.Direction(s.Horizontal), s.Padding(16, 12, 2, 12), s.Height(34), s.Align(s.End), s.Width(s.Fill), s.Background(s.Transparent))
	groupHeaderText  = s.Of(s.FontSize(10.5), s.FontWeight(600), s.LetterSpacing(0.84), s.TextColor(colSelectedText))

	// 空态占满结果区（列表为空时它独占），Grow + Justify 让它上下居中。
	emptyBox      = s.Of(s.Grow(1), s.Justify(s.Center), s.Align(s.Center), s.Direction(s.Vertical), s.Gap(8), s.Padding(24))
	emptyIconWell = s.Of(s.Width(40), s.Height(40), s.Radius(10), s.Align(s.Center), s.Justify(s.Center), s.Background(colIconWellBg), s.BorderWidth(1), s.BorderColor(colIconWellBorder), s.MarginBottom(4))
	emptyGlyph    = s.Of(s.FontSize(18), s.TextColor(colMuted))
	emptyTitle    = s.Of(s.FontSize(14), s.FontWeight(500), s.TextColor(colText))
	emptyDesc     = s.Of(s.FontSize(12.5), s.TextColor(colMuted), s.TextAlign(s.Center))
)
