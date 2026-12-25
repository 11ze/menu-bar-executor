package main

import (
	"errors"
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
	"menubar-executor/internal/library"
	"menubar-executor/internal/runner"
)

type settingsUI struct {
	a     *app
	win   *mygo.Window
	state *library.State
	cards []*commandCard

	cardsSig *ui.Signal[[]*commandCard]
	groups   *ui.Signal[[]string]
	rev      *ui.Signal[int]

	launchAtLogin *ui.Signal[bool]
	// 更新偏好在 mygo 的 updater.json 里，不参与 settings.json 落盘。
	autoCheck    *ui.Signal[bool]
	autoDownload *ui.Signal[bool]

	running     *ui.Signal[bool]
	shortcutKey *ui.Signal[ui.KeyShortcut]

	inputSource *ui.Signal[string]
	inputNames  []string
	inputIDs    map[string]string

	route   *ui.Signal[library.Route]
	selCmd  *ui.Signal[string]
	listQ   *ui.Signal[string]
	histSel *ui.Signal[string]
	records *ui.Signal[[]history.Record]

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

func newSettingsUI(a *app, route library.Route) *settingsUI {
	su := &settingsUI{
		a:                a,
		state:            library.New(a.store.Current()),
		running:          ui.NewSignal(false),
		rev:              ui.NewSignal(0),
		shortcutKey:      ui.NewSignal(parseAccelerator(a.shortcutToApply())),
		route:            ui.NewSignal(route),
		selCmd:           ui.NewSignal(""),
		listQ:            ui.NewSignal(""),
		histSel:          ui.NewSignal(""),
		records:          ui.NewSignalFunc([]history.Record{}, slices.Equal),
		groups:           ui.NewSignalFunc([]string(nil), nil),
		groupVisible:     map[string]*ui.Signal[bool]{},
		ungroupedVisible: ui.NewSignal(true),
	}
	su.rebuildCardsFromState()
	su.syncGroups()
	return su
}

func (su *settingsUI) isWindowVisible() bool {
	return su != nil && su.win != nil && su.win.IsVisible()
}

func (su *settingsUI) presentWindow() {
	// 窗口已开着时跳过 build()，避免重建卡片丢掉未保存编辑。
	if !su.a.sys.settingsWindowVisible(su) {
		su.build()
	}
	su.refreshHistory()
	su.win.Show()
	su.win.Focus()
}

func (su *settingsUI) resetFromStore() {
	su.state.Reset(su.a.store.Current())
}

func (a *app) openSettings() { a.openSettingsRoute(library.SettingsRoute()) }

// 窗口已开着时只提到前台，不切走用户当前停着的侧栏。
func (a *app) openLibraryWindow() {
	if a.sys.settingsWindowVisible(a.settingsUI) {
		log.Printf("命令库已打开，提到前台")
		a.sys.showSettingsWindow(a.settingsUI)
		return
	}
	a.openSettingsRoute(library.AllRoute())
}

func (a *app) openCommandLibrary() { a.openSettingsRoute(library.AllRoute()) }

func (a *app) openAndAddCommand() {
	a.openCommandLibrary()
	if a.settingsUI != nil {
		a.settingsUI.addCommand()
	}
}

func (a *app) openHistoryRecord(recordID string) {
	a.openSettingsRoute(library.HistoryRoute())
	if a.settingsUI != nil {
		a.settingsUI.selectHistoryRecord(recordID)
	}
}

func (a *app) openLibrarySelected() {
	log.Printf("⌘E 打开命令库")
	m := a.model.Peek()
	cmd := m.SelectedCommand()
	if cmd == nil {
		sel := a.sel.Peek()
		for _, it := range m.Items {
			if it.IsCommand() && itemKey(it) == sel {
				cmd = it.Command
				break
			}
		}
	}
	// 关闭面板必须走 hide()：那里才恢复输入法、落盘窗口几何。
	a.hide()
	a.openSettingsRoute(library.AllRoute())
	su := a.settingsUI
	if su == nil || cmd == nil {
		return
	}
	su.goRoute(library.RouteForCommand(*cmd, len(su.state.GroupNames()) > 0))
	if indexOfCommand(su.cards, cmd.ID) >= 0 {
		su.selectCommand(cmd.ID)
	}
}

func (a *app) openSettingsRoute(route library.Route) {
	log.Printf("打开命令库: %+v", route)
	wasVisible := a.sys.settingsWindowVisible(a.settingsUI)
	if !wasVisible {
		a.reloadSettingsIfChanged()
	}
	if a.settingsUI == nil {
		a.settingsUI = newSettingsUI(a, route)
	}
	if !wasVisible {
		a.settingsUI.listQ.Set("")
		a.settingsUI.resetFromStore()
		a.settingsUI.rebuildCardsFromState()
		a.settingsUI.syncGroups()
	}
	a.settingsUI.route.Set(route)
	a.sys.showSettingsWindow(a.settingsUI)
}

func (su *settingsUI) rebuildCardsFromState() {
	drafts := su.state.Drafts()
	cards := make([]*commandCard, 0, len(drafts))
	for i := range drafts {
		cards = append(cards, newCard(&drafts[i]))
	}
	su.cards = cards
	if su.cardsSig == nil {
		su.cardsSig = ui.NewSignalFunc(cards, nil)
	} else {
		su.cardsSig.Set(cards)
	}
}

func (su *settingsUI) syncDraftsFromCards() {
	for _, c := range su.cards {
		su.state.EditDraft(c.commandPeek())
	}
}

func (su *settingsUI) syncCardGroupsFromState() {
	for _, c := range su.cards {
		if d, ok := su.state.Draft(c.id); ok {
			c.group.Set(deref(d.Group))
		}
	}
}

func (su *settingsUI) build() {
	// 窗口已挂载时视图不会重建，信号只 Set 不重造，否则已绑定控件会失联。
	recreate := su.win == nil
	base := su.state.Baseline()
	su.rebuildCardsFromState()
	if su.launchAtLogin == nil {
		su.launchAtLogin = ui.NewSignal(base.LaunchAtLogin)
	} else {
		su.launchAtLogin.Set(base.LaunchAtLogin)
	}
	if su.autoCheck == nil {
		su.autoCheck = ui.NewSignal(su.a.sys.automaticChecks())
	} else {
		su.autoCheck.Set(su.a.sys.automaticChecks())
	}
	if su.autoDownload == nil {
		su.autoDownload = ui.NewSignal(su.a.sys.automaticDownloads())
	} else {
		su.autoDownload.Set(su.a.sys.automaticDownloads())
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
		if base.DefaultInputSource != nil && *base.DefaultInputSource == id {
			current = name
		}
	}
	if cur := base.DefaultInputSource; cur != nil && *cur != "" && current == "不切换" {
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
	opts := mygo.WindowOptions{
		Title:                "MenuBarExecutor",
		StateKey:             libraryStateKey,
		Width:                1080,
		Height:               720,
		MinWidth:             960,
		MinHeight:            600,
		Hidden:               true,
		TitleBarStyle:        mygo.TitleBarHidden,
		TrafficLightPosition: &mygo.Point{X: trafficLightLeft, Y: trafficLightTop},
		Vibrancy:             mygo.VibrancySidebar,
		CornerRadius:         16,
		Content:              ui.View(su.body),
	}
	su.win = mygo.NewWindow(opts)
	su.win.OnClose(su.handleClose)
}

func (su *settingsUI) handleClose(e *mygo.CloseEvent) {
	if su.a != nil && su.a.quitting.Load() {
		su.win = nil
		return
	}
	e.PreventDefault()
	if su.win == nil {
		return
	}
	su.requestClose()
}

func (su *settingsUI) syncGroups() {
	names := su.state.GroupNames()
	if su.groupVisible == nil {
		su.groupVisible = make(map[string]*ui.Signal[bool], len(names))
	}
	seen := make(map[string]bool, len(names))
	for _, name := range names {
		seen[name] = true
		visible := su.state.IsGroupVisible(name)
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
	visible := su.state.IsUngroupedVisible()
	if su.ungroupedVisible == nil {
		su.ungroupedVisible = ui.NewSignal(visible)
	} else {
		su.ungroupedVisible.Set(visible)
	}
	if su.groups == nil {
		su.groups = ui.NewSignalFunc(names, nil)
	} else {
		su.groups.Set(names)
	}
}

func (su *settingsUI) refreshDirty() {
	if su.rev != nil {
		su.rev.Set(su.rev.Peek() + 1)
	}
}

func newCard(c *config.Command) *commandCard {
	return &commandCard{
		id:      c.ID,
		name:    ui.NewSignal(c.Name),
		command: ui.NewSignal(c.Command),
		group:   ui.NewSignal(deref(c.Group)),
		notify:  ui.NewSignal(c.Notification),
		auto:    ui.NewSignal(c.AutoExecute),
		hidden:  ui.NewSignal(c.Hidden),
		dir:     ui.NewSignal(deref(c.WorkingDirectory)),
		direct:  ui.NewSignal(c.DirectExecution),
	}
}

func (c *commandCard) commandPeek() config.Command {
	g := c.group.Peek()
	d := c.dir.Peek()
	return config.Command{
		ID:               c.id,
		Name:             c.name.Peek(),
		Command:          c.command.Peek(),
		Group:            &g,
		WorkingDirectory: &d,
		Notification:     c.notify.Peek(),
		AutoExecute:      c.auto.Peek(),
		Hidden:           c.hidden.Peek(),
		DirectExecution:  c.direct.Peek(),
	}
}

// commandGet 订阅检查器可编辑字段信号以触发脏标记重算；
// 分组由侧栏/拖拽即时落盘不参与脏比对，因此读 Peek 避免无关依赖。
func (c *commandCard) commandGet() config.Command {
	g := c.group.Peek()
	d := c.dir.Get()
	return config.Command{
		ID:               c.id,
		Name:             c.name.Get(),
		Command:          c.command.Get(),
		Group:            &g,
		WorkingDirectory: &d,
		Notification:     c.notify.Get(),
		AutoExecute:      c.auto.Get(),
		Hidden:           c.hidden.Get(),
		DirectExecution:  c.direct.Get(),
	}
}

func (su *settingsUI) refreshHistory() {
	if su.a == nil || su.a.history == nil {
		return
	}
	su.records.Set(su.a.history.Records())
}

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

func truncateBody(s string) string {
	const max = 1200
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "\n…（输出过长，仅显示前 1200 字，完整内容用「复制输出」）"
}

func (su *settingsUI) dryRun(c *commandCard) {
	if su.isRunning() {
		return
	}
	cmd := c.commandPeek()
	cmd.Command = strings.TrimSpace(cmd.Command)
	if cmd.Command == "" {
		notify("命令为空")
		return
	}
	name := strings.TrimSpace(cmd.Name)
	if name == "" {
		name = cmd.Command
	}
	req := runnerCommandFor(&cmd)
	sys := su.a.sys
	// 置位在起 goroutine 之前，同步挡住连点。
	su.setRunning(true)
	go func() {
		sys.runCommand(req, func(o runner.Outcome) {
			detail := strings.TrimRight(o.Output, "\n")
			if f := strings.TrimSpace(o.Failure); f != "" {
				detail += "\n\n" + f
			}
			res, derr := sys.showMessage(mygo.MessageOptions{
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
				sys.copyToClipboard(o.Output)
			}
			su.updateUI(func() { su.setRunning(false) })
		})
	}()
}

func (su *settingsUI) isRunning() bool {
	return su.running != nil && su.running.Get()
}

func (su *settingsUI) setRunning(v bool) {
	if su.running != nil {
		su.running.Set(v)
	}
}

func (su *settingsUI) updateUI(fn func()) {
	if su.win == nil {
		fn()
		return
	}
	su.win.Update(fn)
}

func (su *settingsUI) notifyInSettings(msg string) {
	su.updateUI(func() { notify(msg) })
}

// matchInputName 把旧配置里的输入法父项 ID 对到当前可见的模式项。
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

// 仅在失败时直接弹常驻提示：关窗路径紧随成功返回 Hide，成功提示由调用方决定。
func (su *settingsUI) finishMutation() {
	su.syncGroups()
	su.refreshDirty()
	if !su.dirty() {
		su.a.flushPendingExternalReload()
	}
}

func (su *settingsUI) commit() bool {
	su.syncDraftsFromCards()
	wantLogin := su.launchAtLogin.Peek()
	// 先落系统登录项：失败就放弃保存，避免配置里记着未生效的值。
	if err := su.a.syncLaunchAtLogin(wantLogin); err != nil {
		notifyFail("登录项设置失败", err.Error())
		return false
	}
	if err := su.state.SaveAll(su.prefsFromSignals, su.a.updateSettings); err != nil {
		notifyFail("保存失败", err.Error())
		return false
	}
	su.finishMutation()
	return true
}

func (su *settingsUI) prefsFromSignals(st *config.Settings) {
	st.LaunchAtLogin = su.launchAtLogin.Peek()
	if id := su.inputIDs[su.inputSource.Peek()]; id != "" {
		st.DefaultInputSource = &id
	} else {
		st.DefaultInputSource = nil
	}
}

func (su *settingsUI) setAutoCheckPref() {
	su.a.sys.setAutomaticChecks(su.autoCheck.Peek())
	su.markPrefsSaved()
}

func (su *settingsUI) setAutoDownloadPref() {
	su.a.sys.setAutomaticDownloads(su.autoDownload.Peek())
	su.markPrefsSaved()
}

func (su *settingsUI) markPrefsSaved() {
	notify("已保存 " + time.Now().Format("15:04:05"))
}

func (su *settingsUI) prefsChanged() {
	wantLogin := su.launchAtLogin.Peek()
	if err := su.a.syncLaunchAtLogin(wantLogin); err != nil {
		su.launchAtLogin.Set(su.state.Baseline().LaunchAtLogin)
		notifyFail("登录项设置失败", err.Error())
		return
	}
	if err := su.state.UpdatePrefs(su.prefsFromSignals, su.a.updateSettings); err != nil {
		notifyFail("保存失败", err.Error())
		return
	}
	su.markPrefsSaved()
}

func (su *settingsUI) addCommand() {
	id := config.NewUUID()
	cmd := su.appendNewCommand(config.Command{ID: id, Name: "新命令", Command: "echo hi", Notification: true})
	su.listQ.Set("")
	su.selCmd.Set(id)
	su.notifyInSettings(library.AddedNotice(cmd.Group))
	if su.win != nil {
		su.win.Show()
	}
}

func (su *settingsUI) appendNewCommand(cmd config.Command) config.Command {
	su.syncDraftsFromCards()
	added := su.state.AddCommand(cmd, su.route.Peek())
	su.rebuildCardsFromState()
	su.syncGroups()
	su.refreshDirty()
	return added
}

func (su *settingsUI) cardByID(id string) *commandCard {
	if i := indexOfCommand(su.cards, id); i >= 0 {
		return su.cards[i]
	}
	return nil
}

func (su *settingsUI) saveCard(id string) bool {
	if su.cardByID(id) == nil {
		return false
	}
	su.syncDraftsFromCards()
	saved, err := su.state.SaveOne(id, su.a.updateSettings)
	if err != nil {
		notifyFail("保存失败", err.Error())
		return false
	}
	if !saved {
		return false
	}
	su.finishMutation()
	return true
}

func (su *settingsUI) saveSelectedCard() bool {
	id := ""
	if su.selCmd != nil {
		id = su.selCmd.Peek()
	}
	if !su.saveCard(id) {
		return false
	}
	su.markPrefsSaved()
	return true
}

func (su *settingsUI) undoCard(id string) bool {
	c := su.cardByID(id)
	if c == nil {
		return false
	}
	su.syncDraftsFromCards()
	res := su.state.UndoOne(id)
	if !res.OK {
		return false
	}
	if !res.Removed {
		fillCard(c, res.Restored)
		su.finishMutation()
		return true
	}
	idx := indexOfCommand(su.cards, id)
	rest := make([]*commandCard, 0, len(su.cards)-1)
	rest = append(rest, su.cards[:idx]...)
	rest = append(rest, su.cards[idx+1:]...)
	su.cards = rest
	if su.cardsSig != nil {
		su.cardsSig.Set(rest)
	}
	if su.selCmd != nil && su.selCmd.Peek() == id {
		su.selCmd.Set(res.NextSelectedID)
	}
	su.finishMutation()
	return true
}

func fillCard(c *commandCard, cmd config.Command) {
	c.name.Set(cmd.Name)
	c.command.Set(cmd.Command)
	c.group.Set(deref(cmd.Group))
	c.notify.Set(cmd.Notification)
	c.auto.Set(cmd.AutoExecute)
	c.hidden.Set(cmd.Hidden)
	c.dir.Set(deref(cmd.WorkingDirectory))
	c.direct.Set(cmd.DirectExecution)
}

func (su *settingsUI) cardDirty(c *commandCard) bool {
	// 先读 rev 订阅版本变化，避免早退丢失依赖追踪。
	if su.rev != nil {
		su.rev.Get()
	}
	return su.state.IsCommandDirty(c.commandGet())
}

func (su *settingsUI) cardIsNew(c *commandCard) bool {
	if su.rev != nil {
		su.rev.Get()
	}
	return su.state.IsNew(c.id)
}

func (su *settingsUI) listCards() []*commandCard {
	if su.cardsSig != nil {
		return su.cardsSig.Get()
	}
	return su.cards
}

func (su *settingsUI) dirtyCount() int {
	if su.rev != nil {
		su.rev.Get()
	}
	n := 0
	for _, c := range su.listCards() {
		if su.cardDirty(c) {
			n++
		}
	}
	return n
}

func (su *settingsUI) dirty() bool { return su.dirtyCount() > 0 }

func (su *settingsUI) closeConfirmMessage() string {
	return "有 " + strconv.Itoa(su.dirtyCount()) + " 条命令的修改未保存，仍要关闭吗？"
}

func (su *settingsUI) deleteCard(i int) {
	cards := su.listCards()
	if i < 0 || i >= len(cards) {
		return
	}
	card := cards[i]
	name := strings.TrimSpace(card.name.Peek())
	if name == "" {
		name = card.command.Peek()
	}
	res, err := su.a.sys.showMessage(mygo.MessageOptions{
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

func (su *settingsUI) confirmDelete() {
	if !su.deleteCommandAt(su.deleteIdx) {
		return
	}
	if su.win != nil {
		su.win.Show()
	}
	notify("已删除")
}

func (su *settingsUI) deleteCommandAt(i int) bool {
	cards := su.listCards()
	if i < 0 || i >= len(cards) {
		return false
	}
	id := cards[i].id
	su.syncDraftsFromCards()
	ok, err := su.state.Delete(id, su.a.updateSettings)
	if err != nil {
		notifyFail("保存失败", err.Error())
		return false
	}
	if !ok {
		return false
	}
	su.rebuildCardsFromState()
	if su.selCmd != nil && su.selCmd.Peek() == id {
		su.selCmd.Set("")
	}
	su.finishMutation()
	return true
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
		notifyFail("导入失败", err.Error())
		return
	}
	if err := su.a.store.Replace(st); err != nil {
		notifyFail("导入失败", err.Error())
		return
	}
	su.state.Reset(st)
	su.build()
	su.win.Show()
	notify("已导入 " + paths[0])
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
	su.syncDraftsFromCards()
	st := su.state.ExportSettings()
	if err := config.SaveSettings(path, st); err != nil {
		notifyFail("导出失败", err.Error())
		return
	}
	notify("已导出 " + path)
}

func (su *settingsUI) setGroupVisible(name string, visible bool) {
	if err := su.state.SetGroupVisible(name, visible, su.a.updateSettings); err != nil {
		notifyFail("保存失败", err.Error())
		return
	}
	su.syncGroups()
	su.a.rebuild()
}

func (su *settingsUI) moveGroup(name string, delta int) {
	moved, err := su.state.MoveGroup(name, delta, su.a.updateSettings)
	if err != nil {
		notifyFail("保存失败", err.Error())
		return
	}
	if !moved {
		return
	}
	su.syncGroups()
	su.a.rebuild()
}

func (su *settingsUI) commitGroup(name string) {
	name = strings.TrimSpace(name)
	if name == "" {
		return
	}
	created, err := su.state.CreateGroup(name, su.a.updateSettings)
	if err != nil {
		notifyFail("保存失败", err.Error())
		return
	}
	if !created {
		su.goRoute(library.GroupRoute(name))
		return
	}
	su.syncGroups()
	notify("已新建分组 " + name)
	su.goRoute(library.GroupRoute(name))
}

func (su *settingsUI) renameGroup(oldName, newName string) {
	renamed, err := su.state.RenameGroup(oldName, newName, su.a.updateSettings)
	if errors.Is(err, library.ErrGroupExists) {
		notify("分组已存在：" + strings.TrimSpace(newName))
		return
	}
	if err != nil {
		notifyFail("保存失败", err.Error())
		return
	}
	if !renamed {
		return
	}
	newName = strings.TrimSpace(newName)
	su.syncCardGroupsFromState()
	su.syncGroups()
	su.refreshDirty()
	su.goRoute(library.GroupRoute(newName))
	notify("已重命名为 " + newName)
}

func (su *settingsUI) deleteGroup(name string) {
	res, err := su.a.sys.showMessage(mygo.MessageOptions{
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
	if err := su.state.DeleteGroup(name, su.a.updateSettings); err != nil {
		notifyFail("保存失败", err.Error())
		return
	}
	su.syncCardGroupsFromState()
	su.syncGroups()
	su.refreshDirty()
	su.goRoute(library.AllRoute())
	notify("已删除分组 " + name)
}

func (su *settingsUI) moveGroupBefore(drag, target string) {
	moved, err := su.state.MoveGroupBefore(drag, target, su.a.updateSettings)
	if err != nil {
		notifyFail("保存失败", err.Error())
		return
	}
	if !moved {
		return
	}
	su.syncGroups()
	su.a.rebuild()
}

func (su *settingsUI) moveCommandToGroup(id, group string) {
	moved, err := su.state.MoveCommandToGroup(id, group, su.a.updateSettings)
	if err != nil {
		notifyFail("保存失败", err.Error())
		return
	}
	if !moved {
		return
	}
	su.syncCardGroupsFromState()
	su.syncGroups()
	su.refreshDirty()
	su.a.rebuild()
	notifyGroup(group)
}

func (su *settingsUI) moveCommandTo(drag, target string, after bool) {
	su.syncDraftsFromCards()
	res, err := su.state.MoveCommandTo(drag, target, after, su.a.updateSettings)
	if err != nil {
		notifyFail("保存失败", err.Error())
		return
	}
	if !res.Moved {
		return
	}
	su.reorderCardsFromState()
	su.syncCardGroupsFromState()
	su.a.rebuild()
	if res.GroupChanged {
		su.syncGroups()
		su.refreshDirty()
		notifyGroup(res.TargetGroup)
	}
}

func (su *settingsUI) reorderCardsFromState() {
	byID := make(map[string]*commandCard, len(su.cards))
	for _, c := range su.cards {
		byID[c.id] = c
	}
	drafts := su.state.Drafts()
	ordered := make([]*commandCard, 0, len(drafts))
	for i := range drafts {
		if c, ok := byID[drafts[i].ID]; ok {
			ordered = append(ordered, c)
		} else {
			ordered = append(ordered, newCard(&drafts[i]))
		}
	}
	su.cards = ordered
	if su.cardsSig != nil {
		su.cardsSig.Set(ordered)
	}
}

func notifyGroup(group string) {
	if group == "" {
		notify("已移动到未分组")
		return
	}
	notify("已移动到 " + group)
}

func dragCommandID(v string) (string, bool) {
	return strings.CutPrefix(v, "c:")
}
