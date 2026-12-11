// 设置窗口与更新检查。阶段 3：命令编辑、导入导出、更新检查、登录启动。
package main

import (
	"log"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"menubar-executor/internal/config"
	"menubar-executor/internal/history"
	"menubar-executor/internal/inputsource"
	"menubar-executor/internal/palette"
	"menubar-executor/internal/runner"
)

type settingsUI struct {
	a      *app
	win    *mygo.Window
	cards  []*commandCard
	status *ui.Signal[string]

	// cardsSig / groups / rev 让已挂载的视图跟随数据变化；
	// cards 与 cardsSig 指向同一份切片，供同步逻辑直接下标访问。
	cardsSig *ui.Signal[[]*commandCard]
	groups   *ui.Signal[[]string]
	rev      *ui.Signal[int]

	launchAtLogin *ui.Signal[bool]
	autoCheck     *ui.Signal[bool]

	// pending 表示设置已改在内存、但还没写盘（新增/复制/删除后点保存才落盘）。
	pending bool

	shortcutKey *ui.Signal[ui.KeyShortcut]

	inputSource *ui.Signal[string]
	inputNames  []string
	inputIDs    map[string]string

	section *ui.Signal[string]
	route   *ui.Signal[string]
	selCmd  *ui.Signal[string]
	listQ   *ui.Signal[string]
	histSel *ui.Signal[string]
	records *ui.Signal[[]history.Record]

	groupNames       []string
	deleteIdx        int
	groupVisible     map[string]*ui.Signal[bool]
	ungroupedVisible *ui.Signal[bool]
}

type commandCard struct {
	id      string
	name    *ui.Signal[string]
	command *ui.Signal[string]
	group   *ui.Signal[string]
	notify  *ui.Signal[bool]
	auto    *ui.Signal[bool]
	hidden  *ui.Signal[bool]
	dir     *ui.Signal[string]
	direct  *ui.Signal[bool]
}

// openSettings 打开「设置」分区：托盘「设置」、⌘,、首次启动都走这里，
// 与旧版 LibraryWindowController.show(route: .settings) 一致。
func (a *app) openSettings() { a.openSettingsSection("settings") }

// openCommandLibrary 打开「命令库」分区：面板空态的「打开命令库」「添加命令」走这里。
func (a *app) openCommandLibrary() { a.openSettingsSection("commands") }

// openLibrarySelected 打开命令库并定位到面板当前选中的命令（旧版 ⌘E）。
func (a *app) openLibrarySelected() {
	log.Printf("⌘E 打开命令库")
	cmd := a.model.Peek().SelectedCommand()
	if cmd == nil {
		if k := a.sel.Peek(); strings.HasPrefix(k, "c:") {
			id := strings.TrimPrefix(k, "c:")
			for _, it := range a.model.Peek().Items {
				if it.IsCommand() && it.Command.ID == id {
					cmd = it.Command
					break
				}
			}
		}
	}
	// 旧版 ⌘E 打开命令库后收起面板，避免两个窗口叠着。
	if a.panel != nil {
		a.panel.Hide()
	}
	a.openSettingsSection("commands")
	su := a.settingsUI
	if su == nil || cmd == nil {
		return
	}
	group := ""
	if cmd.Group != nil {
		group = strings.TrimSpace(*cmd.Group)
	}
	route := "all"
	switch {
	case group != "":
		route = "group:" + group
	case len(su.groupNames) > 0:
		route = "ungrouped"
	}
	su.goRoute(route)
	if indexOfCommand(su.cards, cmd.ID) >= 0 {
		su.selectCommand(cmd.ID)
	}
}

// openSettingsSection 打开命令库窗口并切到指定分区（commands / history）。
func (a *app) openSettingsSection(section string) {
	log.Printf("打开命令库: %s", section)
	// 命令库窗口没开着时按 mtime 重读 settings.json；开着时保持现有编辑不覆盖。
	if a.settingsUI == nil || a.settingsUI.win == nil || !a.settingsUI.win.IsVisible() {
		a.reloadSettingsIfChanged()
	}
	if a.settingsUI == nil {
		a.settingsUI = &settingsUI{
			a:           a,
			status:      ui.NewSignal(""),
			rev:         ui.NewSignal(0),
			shortcutKey: ui.NewSignal(parseAccelerator(a.shortcutToApply())),
			section:     ui.NewSignal(section),
			route:       ui.NewSignal("all"),
			selCmd:      ui.NewSignal(""),
			listQ:       ui.NewSignal(""),
			histSel:     ui.NewSignal(""),
			records:     ui.NewSignalFunc([]history.Record{}, recordsEqual),
		}
	}
	// 窗口重新打开时清空命令库搜索，不让上次的关键词留在里面。
	if a.settingsUI.win == nil || !a.settingsUI.win.IsVisible() {
		a.settingsUI.listQ.Set("")
	}
	a.settingsUI.section.Set(section)
	a.settingsUI.route.Set(routeForSection(section))
	showSettingsWindow(a.settingsUI)
}

// showSettingsWindow 渲染并显示命令库窗口。
// 抽成包级变量，测试可替换掉真实窗口，只在入口层面断言分区。
var showSettingsWindow = func(su *settingsUI) {
	// 窗口已开着时只切路由，build() 会重建卡片并丢掉未保存的编辑。
	if su.win != nil && su.win.IsVisible() {
		su.refreshHistory()
	} else {
		su.build()
		su.refreshHistory()
	}
	su.win.Show()
	if f, ok := loadFrame(su.a.libraryPath); ok {
		su.win.SetBounds(mygo.Rectangle{X: f.X, Y: f.Y, Width: f.W, Height: f.H})
	}
	su.win.Focus()
}

func (su *settingsUI) build() {
	// 窗口已挂载时视图不会重建，数据必须走信号更新；信号本身只 Set 不重造，
	// 否则输入框/开关还绑在旧信号上，点了没反应。
	recreate := su.win == nil
	cards := make([]*commandCard, 0, len(su.a.settings.Commands))
	for i := range su.a.settings.Commands {
		cards = append(cards, newCard(&su.a.settings.Commands[i]))
	}
	su.cards = cards
	if su.cardsSig == nil {
		su.cardsSig = ui.NewSignalFunc(cards, nil)
	} else {
		su.cardsSig.Set(cards)
	}
	if su.launchAtLogin == nil {
		su.launchAtLogin = ui.NewSignal(su.a.settings.LaunchAtLogin)
	} else {
		su.launchAtLogin.Set(su.a.settings.LaunchAtLogin)
	}
	if su.autoCheck == nil {
		su.autoCheck = ui.NewSignal(su.a.settings.AutoCheckUpdates)
	} else {
		su.autoCheck.Set(su.a.settings.AutoCheckUpdates)
	}
	su.inputIDs = make(map[string]string, 16)
	su.inputNames = []string{"不切换"}
	su.inputIDs["不切换"] = ""
	current := "不切换"
	for _, src := range inputsource.Sources() {
		id := src.ID
		name := src.Name
		if name == "" {
			name = id
		}
		if _, dup := su.inputIDs[name]; dup {
			name = name + "（" + id + "）"
		}
		su.inputNames = append(su.inputNames, name)
		su.inputIDs[name] = id
		if su.a.settings.DefaultInputSource != nil && *su.a.settings.DefaultInputSource == id {
			current = name
		}
	}
	if cur := su.a.settings.DefaultInputSource; cur != nil && *cur != "" && current == "不切换" {
		if label := matchInputName(*cur, su.inputIDs); label != "" {
			current = label
		}
	}
	if su.inputSource == nil {
		su.inputSource = ui.NewSignal(current)
	} else {
		su.inputSource.Set(current)
	}
	su.syncGroups()
	if !recreate {
		if id := su.selCmd.Peek(); id != "" && indexOfCommand(su.cards, id) < 0 {
			su.selCmd.Set("")
		}
		su.refreshDirty()
		return
	}
	// 直接带记忆尺寸创建：先建 1080×720 再 SetBounds 会让 mygo 首帧只部分重绘，
	// 顶部标题栏留白（实测 960×600 时红黄绿圆点和标题消失）。
	opts := mygo.WindowOptions{
		Title:             "MenuBarExecutor",
		Width:             1080,
		Height:            720,
		MinWidth:          960,
		MinHeight:         600,
		Hidden:            true,
		TitleBarStyle:     mygo.TitleBarHidden,
		HideWindowButtons: true,
		CornerRadius:      15,
		Content:           ui.View(su.body),
	}
	if f, ok := loadFrame(su.a.libraryPath); ok {
		opts.Width, opts.Height = f.W, f.H
	}
	su.win = mygo.NewWindow(opts)
	su.win.OnClose(su.handleClose)
}

// handleClose 处理命令库窗口的关闭请求。
// 退出流程中必须放行：mygo 的 Quit 会先逐个关闭窗口，任何窗口 PreventDefault
// 都会取消整个退出（脚本用 --settings 启动后这个窗口一直在，于是应用退不掉）。
// 其余情况拦下关闭，改走 requestClose（有未保存改动先问）。
func (su *settingsUI) handleClose(e *mygo.CloseEvent) {
	if su.a != nil && su.a.quitting.Load() {
		// 窗口马上就被销毁，清掉引用，避免退出被别处取消后再打开用到死窗口。
		su.win = nil
		return
	}
	e.PreventDefault()
	if su.win == nil {
		return
	}
	su.requestClose()
}

// syncGroups 用 settings 重算侧栏分组，并原地更新已挂载视图读的信号。
// 用 ManagedGroupNames：新建的空分组也要出现在侧栏（旧版 managedGroupNames）。
func (su *settingsUI) syncGroups() {
	su.groupNames = palette.ManagedGroupNames(su.a.settings.Commands, su.a.settings.GroupOrder)
	if su.groupVisible == nil {
		su.groupVisible = make(map[string]*ui.Signal[bool], len(su.groupNames))
	}
	seen := make(map[string]bool, len(su.groupNames))
	for _, name := range su.groupNames {
		name := name
		seen[name] = true
		visible := !palette.IsGroupHidden(su.a.settings.HiddenGroups, &name)
		if sig, ok := su.groupVisible[name]; ok {
			sig.Set(visible)
		} else {
			su.groupVisible[name] = ui.NewSignal(visible)
		}
	}
	for name := range su.groupVisible {
		if !seen[name] {
			delete(su.groupVisible, name)
		}
	}
	visible := !su.a.settings.HideUngrouped
	if su.ungroupedVisible == nil {
		su.ungroupedVisible = ui.NewSignal(visible)
	} else {
		su.ungroupedVisible.Set(visible)
	}
	if su.groups == nil {
		su.groups = ui.NewSignalFunc(su.groupNames, nil)
	} else {
		su.groups.Set(su.groupNames)
	}
}

// refreshDirty 通知界面重新判断「未保存」：提交、还原等只改 settings 的场景没有卡片信号变化。
func (su *settingsUI) refreshDirty() {
	if su.rev != nil {
		su.rev.Set(su.rev.Peek() + 1)
	}
}

// remapCardGroups 在分组改名/删除后同步卡片里的分组名，避免之后保存又把旧名写回。
func (su *settingsUI) remapCardGroups(oldName, newName string) {
	for _, c := range su.cards {
		if strings.TrimSpace(c.group.Peek()) == oldName {
			c.group.Set(newName)
		}
	}
}

func newCard(c *config.Command) *commandCard {
	group := ""
	if c.Group != nil {
		group = *c.Group
	}
	return &commandCard{
		id:      c.ID,
		name:    ui.NewSignal(c.Name),
		command: ui.NewSignal(c.Command),
		group:   ui.NewSignal(group),
		notify:  ui.NewSignal(c.Notification),
		auto:    ui.NewSignal(c.AutoExecute),
		hidden:  ui.NewSignal(c.Hidden),
		dir:     ui.NewSignal(deref(c.WorkingDirectory)),
		direct:  ui.NewSignal(c.DirectExecution),
	}
}

func (su *settingsUI) refreshHistory() {
	su.records.Set(su.a.history.Records())
}

// selectHistoryRecord 让历史列表选中指定记录（点执行通知进来时用）。
func (su *settingsUI) selectHistoryRecord(id string) {
	if id == "" || su.histSel == nil {
		return
	}
	su.histSel.Set(id)
}

func shortcutLabel(acc string) string {
	if acc == "" {
		return "未设置"
	}
	return acc
}

// truncateBody 限制试跑结果长度，避免浮层被超长输出撑爆。
// 原生 NSAlert 的 Detail 不滚动，太长会撑出屏幕：只放前 1200 字，
// 完整输出走弹窗里的「复制输出」。
func truncateBody(s string) string {
	const max = 1200
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "\n…（输出过长，仅显示前 1200 字，完整内容用「复制输出」）"
}

// dryRun 试跑命令：不记历史、不发通知，结果用原生弹窗展示并可复制。
func (su *settingsUI) dryRun(c *commandCard) {
	text := strings.TrimSpace(c.command.Peek())
	if text == "" {
		su.status.Set("命令为空")
		return
	}
	name := strings.TrimSpace(c.name.Peek())
	if name == "" {
		name = text
	}
	su.status.Set("试跑中…")
	// 与实际执行走同一套参数：直接执行标记跳过 ~/.zshrc，工作目录一致，
	// 否则试跑的结果（和耗时）会和面板里执行对不上。
	req := runner.Command{
		Command:          text,
		WorkingDirectory: strings.TrimSpace(c.dir.Peek()),
		DirectExecution:  c.direct.Peek(),
		Timeout:          runner.DefaultTimeout,
		MaxOutputBytes:   runner.DefaultMaxOutputBytes,
	}
	go func() {
		runner.Run(req, func(o runner.Outcome) {
			detail := strings.TrimRight(o.Output, "\n")
			if f := strings.TrimSpace(o.Failure); f != "" {
				detail += "\n\n" + f
			}
			res, derr := mygo.Dialog.Message(mygo.MessageOptions{
				Parent:        su.win,
				Type:          mygo.MessageInfo,
				Title:         "试跑: " + name,
				Message:       "退出码 " + strconv.Itoa(o.ExitCode),
				Detail:        truncateBody(detail),
				Buttons:       []string{"关闭", "复制输出"},
				DefaultButton: 0,
				CancelButton:  0,
			})
			if derr == nil && res.Button == 1 {
				mygo.Clipboard.WriteText(o.Output)
			}
			su.win.Update(func() { su.status.Set("试跑完成") })
		})
	}()
}

// matchInputName 把旧配置里的输入法父项 ID 对到当前可见的模式项。
// 旧版本列表里同时有 com.tencent.inputmethod.wetype 和它的 .pinyin 模式，
// 现在只列可选中的模式项。对不上就会让设置页误显示“不切换”。
func matchInputName(saved string, ids map[string]string) string {
	best := ""
	bestLen := 0
	for label, id := range ids {
		if id == "" || !strings.HasPrefix(id, saved+".") {
			continue
		}
		if best == "" || len(id) < bestLen {
			best, bestLen = label, len(id)
		}
	}
	return best
}

func cmdIDPrefix(id string) string {
	if len(id) > 8 {
		return "ID " + id[:8]
	}
	return "ID " + id
}

// commit 把卡片内容合并回 settings 并写盘。
func (su *settingsUI) commit() {
	cmds := su.apply()
	st := su.a.settings
	st.Commands = cmds
	su.prefsFromSignals(&st)
	// 先把「登录时启动」落到系统：系统调用失败就放弃保存，避免配置里记着 true
	// 而系统并未生效（旧版 setLaunchAtLogin 同样先改系统项再落盘）。
	if err := su.a.syncLaunchAtLogin(st.LaunchAtLogin); err != nil {
		su.status.Set(err.Error())
		return
	}
	if err := su.a.saveSettings(st); err != nil {
		su.status.Set("保存失败: " + err.Error())
		return
	}
	su.a.settings = st
	su.pending = false
	su.syncGroups()
	su.refreshDirty()
	su.status.Set("已保存 " + time.Now().Format("15:04:05"))
}

// prefsFromSignals 把设置分区的三个偏好项从信号写进 st。
func (su *settingsUI) prefsFromSignals(st *config.Settings) {
	st.LaunchAtLogin = su.launchAtLogin.Peek()
	st.AutoCheckUpdates = su.autoCheck.Peek()
	if id := su.inputIDs[su.inputSource.Peek()]; id != "" {
		st.DefaultInputSource = &id
	} else {
		st.DefaultInputSource = nil
	}
}

// prefsChanged 把三个偏好项立刻落盘。设置分区没有保存按钮（commit 只在命令分区
// 和检查器里能触发），拨完开关不落盘等于什么都没发生。
// 只写这三项、不碰 Commands：检查器里未保存的编辑不能被顺带提交。
func (su *settingsUI) prefsChanged() {
	st := su.a.settings
	su.prefsFromSignals(&st)
	// 先落系统登录项再写文件，系统调用失败就保持原状（同 commit）。
	if err := su.a.syncLaunchAtLogin(st.LaunchAtLogin); err != nil {
		// 系统登录项没设成功就把开关回滚到上次保存的值，别让界面显示已开。
		su.launchAtLogin.Set(su.a.settings.LaunchAtLogin)
		su.status.Set(err.Error())
		return
	}
	if err := su.a.saveSettings(st); err != nil {
		su.status.Set("保存失败: " + err.Error())
		return
	}
	su.a.settings = st
	su.status.Set("已保存 " + time.Now().Format("15:04:05"))
}

// saveCurrent 把 a.settings 原样写盘（不经过卡片合并），用于新增/删除后。
func (su *settingsUI) saveCurrent() {
	if err := su.a.saveSettings(su.a.settings); err != nil {
		su.status.Set("保存失败: " + err.Error())
		return
	}
	// 内存里的 settings 已落盘（含新增/复制/删除），未保存提示可清除；
	// 卡片字段本身的改动仍由 dirty 的逐字段比对负责。
	su.pending = false
	su.refreshDirty()

}
func (su *settingsUI) apply() []config.Command {
	cmds := make([]config.Command, 0, len(su.cards))
	for i := range su.cards {
		c := su.cards[i]
		var old config.Command
		for _, x := range su.a.settings.Commands {
			if x.ID == c.id {
				old = x
				break
			}
		}
		old.ID = c.id
		old.Name = c.name.Peek()
		old.Command = c.command.Peek()
		if g := strings.TrimSpace(c.group.Peek()); g != "" {
			old.Group = &g
		} else {
			old.Group = nil
		}
		old.Notification = c.notify.Peek()
		old.AutoExecute = c.auto.Peek()
		old.Hidden = c.hidden.Peek()
		if d := strings.TrimSpace(c.dir.Peek()); d != "" {
			old.WorkingDirectory = &d
		} else {
			old.WorkingDirectory = nil
		}
		old.DirectExecution = c.direct.Peek()
		cmds = append(cmds, old)
	}
	return cmds
}

func (su *settingsUI) addCommand() {
	id, err := history.NewUUID()
	if err != nil {
		su.status.Set("创建失败: " + err.Error())
		return
	}
	su.a.settings.Commands = append(su.apply(), config.Command{ID: id, Name: "新命令", Command: "echo hi", Notification: true})
	su.pending = true
	su.selCmd.Set(id)
	su.build()
	su.status.Set("已新增，点「保存更改」后生效")
	su.win.Show()
}

// dirty 报告卡片里是否有未提交的修改。
// 按 ID 比对：卡片按分组/拖拽排序，和 settings.Commands 的下标不保证一致，
// 早期按 i 比对会在顺序变化后误判成「没有修改」。
func (su *settingsUI) dirty() bool {
	// 先读信号再判断 pending：否则 pending 为 true 时提前返回，
	// 「未保存」提示没有订阅任何信号，保存/还原后不会消失。
	if su.rev != nil {
		su.rev.Get()
	}
	cards := su.cards
	if su.cardsSig != nil {
		cards = su.cardsSig.Get()
	}
	if su.pending {
		return true
	}
	cmds := su.a.settings.Commands
	if len(cmds) != len(cards) {
		return true
	}
	byID := make(map[string]config.Command, len(cmds))
	for _, c := range cmds {
		byID[c.ID] = c
	}
	for _, c := range cards {
		cm, ok := byID[c.id]
		if !ok {
			return true
		}
		group := ""
		if cm.Group != nil {
			group = *cm.Group
		}
		if c.name.Get() != cm.Name || c.command.Get() != cm.Command ||
			c.group.Get() != group || c.notify.Get() != cm.Notification ||
			c.auto.Get() != cm.AutoExecute || c.hidden.Get() != cm.Hidden ||
			c.direct.Get() != cm.DirectExecution {
			return true
		}
		dir := ""
		if cm.WorkingDirectory != nil {
			dir = *cm.WorkingDirectory
		}
		if c.dir.Get() != dir {
			return true
		}
	}
	return false
}

// deleteCard 删除前确认，避免误删。走原生 NSAlert sheet，与旧版
// CommandInspectorView 的 .alert("删除命令？") 一致。
func (su *settingsUI) deleteCard(i int) {
	cmds := su.apply()
	if i < 0 || i >= len(cmds) {
		return
	}
	name := strings.TrimSpace(cmds[i].Name)
	if name == "" {
		name = cmds[i].Command
	}
	res, err := mygo.Dialog.Message(mygo.MessageOptions{
		Parent:             su.win,
		Type:               mygo.MessageWarning,
		Title:              "删除命令？",
		Message:            "将删除「" + name + "」。此操作无法撤销。",
		Buttons:            []string{"删除命令", "取消"},
		DefaultButton:      0,
		CancelButton:       1,
		DestructiveButtons: []int{0},
	})
	if err != nil || res.Button != 0 {
		return
	}
	su.deleteIdx = i
	su.confirmDelete()
}

// confirmDelete 执行删除（确认已由原生弹窗完成）。
func (su *settingsUI) confirmDelete() {
	i := su.deleteIdx
	cmds := su.apply()
	if i < 0 || i >= len(cmds) {
		return
	}
	su.a.settings.Commands = append(cmds[:i:i], cmds[i+1:]...)
	su.pending = true
	su.build()
	su.win.Show()
	su.status.Set("已删除，点「保存更改」后生效")
}

func (su *settingsUI) importSettings() {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Title:  "导入设置",
		Parent: su.win,
		Filters: []mygo.FileFilter{
			{Name: "JSON", Extensions: []string{"json"}},
		},
	})
	if err != nil || len(paths) == 0 {
		return
	}
	st, err := config.LoadSettings(paths[0])
	if err != nil {
		su.status.Set("导入失败: " + err.Error())
		return
	}
	if err := su.a.saveSettings(st); err != nil {
		su.status.Set("导入失败: " + err.Error())
		return
	}
	su.a.settings = st
	su.pending = false
	su.build()
	su.win.Show()
	su.status.Set("已导入 " + paths[0])
}

func (su *settingsUI) exportSettings() {
	path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
		Title:       "导出设置",
		Parent:      su.win,
		DefaultPath: "menu-bar-executor-settings.json",
	})
	if err != nil || path == "" {
		return
	}
	st := su.a.settings
	st.Commands = su.apply()
	if err := config.SaveSettings(path, st); err != nil {
		su.status.Set("导出失败: " + err.Error())
		return
	}
	su.status.Set("已导出 " + path)
}

// checkUpdates 手动检查：跳过 24h 间隔，有新版时提示下载或跳过该版本；
// 与旧版一致只提示、不自替换。
func (su *settingsUI) checkUpdates() {
	su.status.Set("检查中…")
	go func() {
		release, err := fetchLatestRelease()
		if err != nil {
			msg := "检查失败: " + err.Error()
			if err == errRateLimited {
				msg = "检查失败: GitHub 限流，稍后重试"
			}
			su.win.Update(func() { su.status.Set(msg) })
			return
		}
		su.touchCheckDate()
		if !updateAvailable(release.Tag) {
			su.win.Update(func() { su.status.Set("已是最新版本 " + appVersion) })
			return
		}
		su.win.Update(func() {
			su.status.Set("发现新版本 " + release.Tag)
			res, derr := mygo.Dialog.Message(mygo.MessageOptions{
				Type:    mygo.MessageInfo,
				Title:   "发现新版本 " + release.Tag,
				Message: "当前 " + appVersion + "。打开下载页，或跳过该版本（只抑制自动检查）。",
				Buttons: []string{"打开下载页", "跳过此版本", "稍后"},
			})
			if derr != nil {
				return
			}
			switch res.Button {
			case 0:
				if release.URL != "" {
					_ = mygo.Shell.OpenExternal(release.URL)
				}
			case 1:
				v := release.Tag
				su.a.settings.SkippedVersion = &v
				su.saveCurrent()
				su.status.Set("已跳过 " + release.Tag)
			}
		})
	}()
}

// touchCheckDate 记录成功检查时间并在状态栏提示。
// 检查时间写的是 a.settings（归 UI 线程所有），整段落回主线程执行。
func (su *settingsUI) touchCheckDate() {
	su.win.Update(func() {
		su.a.touchUpdateCheck()
		if su.a.settings.LastUpdateCheckDate != nil {
			su.status.Set("检查于 " + su.a.settings.LastUpdateCheckDate.Format("15:04:05"))
		}
	})
}

// groupsSection 列出全部分组：顺序调整与显示/隐藏（含未分组）。
func (su *settingsUI) setGroupVisible(name string, visible bool) {
	su.a.settings.HiddenGroups = palette.SetGroupHidden(su.a.settings.HiddenGroups, name, !visible)
	su.saveCurrent()
	su.syncGroups()
	su.a.rebuild()
}

// reorderGroup 只改 settings.GroupOrder，返回顺序是否真的变了。
// 与 apply 分开是刻意的：apply 会把检查器里所有未保存的编辑一起提交并写盘，
// 用户点「上移/下移」不该顺带保存他还没确认的字段改动
// （与 moveCommandToGroup 的约定一致）。
func reorderGroup(st *config.Settings, name string, delta int) bool {
	order := palette.MoveGroup(st.GroupOrder, st.Commands, name, delta)
	if slices.Equal(order, st.GroupOrder) {
		return false
	}
	st.GroupOrder = order
	return true
}

// moveGroup 调整分组顺序并落盘。
func (su *settingsUI) moveGroup(name string, delta int) {
	if !reorderGroup(&su.a.settings, name, delta) {
		return
	}
	su.saveCurrent()
	su.syncGroups()
	su.a.rebuild()
}
