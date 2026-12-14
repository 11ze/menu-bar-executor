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
	a     *app
	win   *mygo.Window
	cards []*commandCard

	// cardsSig / groups / rev 让已挂载的视图跟随数据变化；
	// cards 与 cardsSig 指向同一份切片，供同步逻辑直接下标访问。
	cardsSig *ui.Signal[[]*commandCard]
	groups   *ui.Signal[[]string]
	rev      *ui.Signal[int]

	launchAtLogin *ui.Signal[bool]
	// 更新偏好在 mygo 的 updater.json 里，不在 settings.json：改动直接交给插件，
	// 不参与 prefsFromSignals 的落盘。
	autoCheck    *ui.Signal[bool]
	autoDownload *ui.Signal[bool]

	// savedCmds 是磁盘上最后保存的那份命令（深拷贝）。dirty 按 id 拿卡片当前值和
	// 它比：新增又删掉这类回到原样的操作就不算未保存，改一条也不牵连别条。
	savedCmds []config.Command

	// running 表示底栏的「试跑」有任务在跑：按钮据此换成进行态并停用。
	running     *ui.Signal[bool]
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

// openSettings 打开「设置」分区：首次启动走这里，
// 与旧版 LibraryWindowController.show(route: .settings) 一致。
func (a *app) openSettings() { a.openSettingsSection("settings") }

// openLibraryWindow 是托盘「设置」与 ⌘, 的入口：窗口没开着时落「全部命令」，
// 已经开着时只提到前台，不切走用户正在看的侧栏。
func (a *app) openLibraryWindow() {
	if settingsWindowVisible(a.settingsUI) {
		log.Printf("命令库已打开，提到前台")
		showSettingsWindow(a.settingsUI)
		return
	}
	a.openSettingsSection("commands")
}

// settingsWindowVisible 抽成包级变量，测试可替换掉真实窗口的可见性判断。
var settingsWindowVisible = func(su *settingsUI) bool {
	return su != nil && su.win != nil && su.win.IsVisible()
}

// openCommandLibrary 打开「命令库」分区：面板空态的「打开命令库」「添加命令」走这里。
func (a *app) openCommandLibrary() { a.openSettingsSection("commands") }

// openLibrarySelected 打开命令库并定位到面板当前选中的命令（旧版 ⌘E）。
func (a *app) openLibrarySelected() {
	log.Printf("⌘E 打开命令库")
	cmd := a.model.Peek().SelectedCommand()
	if cmd == nil {
		if id, ok := dragCommandID(a.sel.Peek()); ok {
			for _, it := range a.model.Peek().Items {
				if it.IsCommand() && it.Command.ID == id {
					cmd = it.Command
					break
				}
			}
		}
	}
	// 旧版 ⌘E 打开命令库后收起面板，避免两个窗口叠着。关闭走 hide()：那里才恢复
	// 输入法、落盘窗口几何，直接调 panel.Hide() 会漏掉这些。
	a.hide()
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
	if !settingsWindowVisible(a.settingsUI) {
		a.reloadSettingsIfChanged()
	}
	if a.settingsUI == nil {
		a.settingsUI = &settingsUI{
			a:           a,
			running:     ui.NewSignal(false),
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
	// 窗口重新打开时清空命令库搜索，不让上次的关键词留在里面；
	// 磁盘上的配置可能刚重读过，未保存的比对基准跟着刷新。
	if !settingsWindowVisible(a.settingsUI) {
		a.settingsUI.listQ.Set("")
		a.settingsUI.markSaved()
	}
	a.settingsUI.section.Set(section)
	a.settingsUI.route.Set(routeForSection(section))
	showSettingsWindow(a.settingsUI)
}

// showSettingsWindow 渲染并显示命令库窗口。
// 抽成包级变量，测试可替换掉真实窗口，只在入口层面断言分区。
var showSettingsWindow = func(su *settingsUI) {
	// 窗口已开着时只切路由，build() 会重建卡片并丢掉未保存的编辑。
	if settingsWindowVisible(su) {
		su.refreshHistory()
	} else {
		su.build()
		su.refreshHistory()
	}
	su.win.Show()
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
	// 更新偏好从插件读：它以 updater.json 为准，第一次打开设置时这里只是回显。
	if su.autoCheck == nil {
		su.autoCheck = ui.NewSignal(automaticChecks())
	} else {
		su.autoCheck.Set(automaticChecks())
	}
	if su.autoDownload == nil {
		su.autoDownload = ui.NewSignal(automaticDownloads())
	} else {
		su.autoDownload.Set(automaticDownloads())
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
	// 窗口几何由 StateKey 记住（window-state.json）：有记录时 mygo 在创建窗口时
	// 直接用它，不必先建 1080×720 再 SetBounds——那样首帧只部分重绘，顶部标题栏
	// 留白（实测 960×600 时红黄绿圆点和标题消失）。下面是首次启动的默认尺寸。
	opts := mygo.WindowOptions{
		Title:         "MenuBarExecutor",
		StateKey:      libraryStateKey,
		Width:         1080,
		Height:        720,
		MinWidth:      960,
		MinHeight:     600,
		Hidden:        true,
		TitleBarStyle: mygo.TitleBarHidden,
		// 用原生红绿灯：关闭/最小化/缩放的行为、图标、悬停符号都归系统，
		// 只挪到自定义头部里。位置取系统窗口的常态（y 18，圆心 25），别为了
		// 对齐文字去挪它——它是原生控件，对不齐是自绘头部的事，改头部里的字。
		TrafficLightPosition: &mygo.Point{X: trafficLightLeft, Y: trafficLightTop},
		Vibrancy:             mygo.VibrancySidebar,
		CornerRadius:         16,
		Content:              ui.View(su.body),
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

// refreshDirty 通知界面重新判断「未保存」：只改 settings 不提卡片信号的那些路径靠它刷新。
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

// runCommand 是真正跑命令的入口，抽成变量好让测试盯住「只起一个进程」。
var runCommand = runner.Run

// dryRun 试跑命令：不记历史、不发通知，结果用原生弹窗展示并可复制。
//
// 进行中时就占住「试跑」按钮（文案变「试跑中…」并停用，见 runBtn），
// 一是不必再拿一条限时提示去猜要跑多久，二是挡住连点起第二个进程——
// 结果弹窗是模态的，两次会排着弹。
func (su *settingsUI) dryRun(c *commandCard) {
	if su.isRunning() {
		return
	}
	text := strings.TrimSpace(c.command.Peek())
	if text == "" {
		notify("命令为空")
		return
	}
	name := strings.TrimSpace(c.name.Peek())
	if name == "" {
		name = text
	}
	// 与实际执行走同一套参数：直接执行标记跳过 ~/.zshrc，工作目录一致，
	// 否则试跑的结果（和耗时）会和面板里执行对不上。
	req := runner.Command{
		Command:          text,
		WorkingDirectory: strings.TrimSpace(c.dir.Peek()),
		DirectExecution:  c.direct.Peek(),
		Timeout:          runner.DefaultTimeout,
		MaxOutputBytes:   runner.DefaultMaxOutputBytes,
	}
	// 置位要在起 goroutine 之前：连点的第二下也是这个函数，同步挡住。
	su.setRunning(true)
	go func() {
		runCommand(req, func(o runner.Outcome) {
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
			// 弹窗已经把结果给全了，不再补一条「试跑完成」。
			su.finishDryRun()
		})
	}()
}

// isRunning 报告「试跑」是否正在跑。测试里手搭的 settingsUI 没这个信号，当没跑。
func (su *settingsUI) isRunning() bool {
	return su.running != nil && su.running.Get()
}

// setRunning 记下试跑的开始和结束。信号归 UI 线程，后台回调要走 win.Update。
func (su *settingsUI) setRunning(v bool) {
	if su.running != nil {
		su.running.Set(v)
	}
}

// updateUI 在命令库窗口的上下文里跑 fn。信号和提示都归 UI 线程，后台回调
// 必须经这里。单测手搭的 settingsUI 没有窗口，就直接跑：否则「跑完复位」
// 这类逻辑永远测不到。
func (su *settingsUI) updateUI(fn func()) {
	if su.win == nil {
		fn()
		return
	}
	su.win.Update(fn)
}

// notifyInSettings 把提示发到命令库窗口自己的上下文。addCommand 会被面板
// 空态的「添加命令」调用，那时 ui.Current 是面板（见 status_toast.go），
// 提示会落在面板上：用户一点命令库，面板失焦隐藏，提示就跟着没了。
func (su *settingsUI) notifyInSettings(msg string) {
	su.updateUI(func() { notify(msg) })
}

// finishDryRun 收尾试跑：把按钮从进行态放回来。抽出来是为了能单独测——
// 真正的收尾回调后面还跟着原生结果弹窗，测试里弹不出来。
func (su *settingsUI) finishDryRun() {
	su.updateUI(func() { su.setRunning(false) })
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

// commit 把整张命令表写盘，返回有没有写成功：「保存并关闭」走它。
//
// 成功时不弹提示：那条路上窗口紧接着就藏起来，弹了也没人看得见（见 status_toast.go
// 的寿命说明）。失败仍在这里直接弹常驻红提示：只有这里知道是登录项还是写盘出的
// 问题，调用方没有第二处能说清。调用方据返回值决定要不要关窗——失败时窗口得留着，
// 否则那条红提示跟着窗口一起消失。
func (su *settingsUI) commit() bool {
	cmds := su.apply()
	st := su.a.settings
	st.Commands = cmds
	su.prefsFromSignals(&st)
	// 先把「登录时启动」落到系统：系统调用失败就放弃保存，避免配置里记着 true
	// 而系统并未生效（旧版 setLaunchAtLogin 同样先改系统项再落盘）。
	if err := su.a.syncLaunchAtLogin(st.LaunchAtLogin); err != nil {
		notifyFail("登录项设置失败", err.Error())
		return false
	}
	if err := su.a.saveSettings(st); err != nil {
		notifyFail("保存失败", err.Error())
		return false
	}
	su.a.settings = st
	su.markSaved()
	su.syncGroups()
	su.refreshDirty()
	return true
}

// prefsFromSignals 把设置分区的偏好项从信号写进 st。
// 更新相关的两项不在其中：它们归 updater 插件，见 setAutoCheckPref 与 setAutoDownloadPref。
func (su *settingsUI) prefsFromSignals(st *config.Settings) {
	st.LaunchAtLogin = su.launchAtLogin.Peek()
	if id := su.inputIDs[su.inputSource.Peek()]; id != "" {
		st.DefaultInputSource = &id
	} else {
		st.DefaultInputSource = nil
	}
}

// 两个开关各写各的：另一个开关在界面上的值可能已经过期（用户在更新窗口里刚
// 改过），一起写回等于把它悄悄盖回去。
func (su *settingsUI) setAutoCheckPref() {
	setAutomaticChecks(su.autoCheck.Peek())
	su.markPrefsSaved()
}

func (su *settingsUI) setAutoDownloadPref() {
	setAutomaticDownloads(su.autoDownload.Peek())
	su.markPrefsSaved()
}

// markPrefsSaved 是「已落盘」的统一提示：设置分区的偏好项、以及窗口还开着时的
// 保存（保存当前条、⌘S）都用它，措辞和时间格式只有一处。
func (su *settingsUI) markPrefsSaved() {
	notify("已保存 " + time.Now().Format("15:04:05"))
}

// prefsChanged 把设置分区的偏好项立刻落盘。设置分区没有保存按钮（commit 只在命令分区
// 和检查器里能触发），拨完开关不落盘等于什么都没发生。
// 命令表写磁盘真相，工作副本不换：检查器里未保存的编辑和新增行不能被顺带提交或抹掉。
func (su *settingsUI) prefsChanged() {
	st := su.diskSettings()
	su.prefsFromSignals(&st)
	// 先落系统登录项再写文件，系统调用失败就保持原状（同 commit）。
	if err := su.a.syncLaunchAtLogin(st.LaunchAtLogin); err != nil {
		// 系统登录项没设成功就把开关回滚到上次保存的值，别让界面显示已开。
		su.launchAtLogin.Set(su.a.settings.LaunchAtLogin)
		notifyFail("登录项设置失败", err.Error())
		return
	}
	if err := su.a.saveSettings(st); err != nil {
		notifyFail("保存失败", err.Error())
		return
	}
	su.prefsFromSignals(&su.a.settings)
	su.markPrefsSaved()
}

// saveCurrent 用于排序、换组、分组改名与分组显隐这些即时落盘的动作。写盘只带磁盘真相
// （结构改动已经同步进快照），卡片上还没点「保存更改」的字段编辑留在内存里。
func (su *settingsUI) saveCurrent() {
	st := su.diskSettings()
	if err := su.a.saveSettings(st); err != nil {
		notifyFail("保存失败", err.Error())
		return
	}
	su.savedCmds = cloneCommands(st.Commands)
	su.refreshDirty()
}

// diskSettings 是设置分区写盘的整份设置：命令表取磁盘真相，偏好项由调用方填。
func (su *settingsUI) diskSettings() config.Settings {
	st := su.a.settings
	st.Commands = su.diskCommands()
	return st
}

// diskCommands 是即时落盘要写的命令表：以磁盘快照打底——顺序与分组归属已由对应的
// 结构动作同步进快照——只把工作副本里还没保存过的新增行原样补在末尾。
func (su *settingsUI) diskCommands() []config.Command {
	out := cloneCommands(su.savedCmds)
	for _, c := range su.a.settings.Commands {
		if _, ok := su.savedCmd(c.ID); !ok {
			out = append(out, c)
		}
	}
	return out
}

// apply 用卡片当前值重建整张命令表（顺序跟卡片一致）。
func (su *settingsUI) apply() []config.Command { return su.applyExcept("") }

// applyExcept 同上，但跳过 skipID 那条：删掉它以后内存副本里就不该再有它。
func (su *settingsUI) applyExcept(skipID string) []config.Command {
	cmds := make([]config.Command, 0, len(su.cards))
	for _, c := range su.cards {
		if skipID != "" && c.id == skipID {
			continue
		}
		var old config.Command
		for _, x := range su.a.settings.Commands {
			if x.ID == c.id {
				old = x
				break
			}
		}
		cmds = append(cmds, commandOfCard(c, old))
	}
	return cmds
}

// commandOfCard 用卡片上的当前值盖住 base，得到这一条要落盘的命令。
// 分组和工作目录按落盘规则归一：去空白，空串等于没有。
func commandOfCard(c *commandCard, base config.Command) config.Command {
	base.ID = c.id
	base.Name = c.name.Peek()
	base.Command = c.command.Peek()
	if g := strings.TrimSpace(c.group.Peek()); g != "" {
		base.Group = &g
	} else {
		base.Group = nil
	}
	base.Notification = c.notify.Peek()
	base.AutoExecute = c.auto.Peek()
	base.Hidden = c.hidden.Peek()
	if d := strings.TrimSpace(c.dir.Peek()); d != "" {
		base.WorkingDirectory = &d
	} else {
		base.WorkingDirectory = nil
	}
	base.DirectExecution = c.direct.Peek()
	return base
}

func (su *settingsUI) addCommand() {
	id, err := history.NewUUID()
	if err != nil {
		notifyFail("创建命令失败", err.Error())
		return
	}
	cmd := su.appendNewCommand(config.Command{ID: id, Name: "新命令", Command: "echo hi", Notification: true})
	su.listQ.Set("")
	su.selCmd.Set(id)
	su.build()
	// 这条可能从面板的「添加命令」触发，必须发到命令库窗口，否则提示落在
	// 面板上、面板一失焦隐藏就没了（见 notifyInSettings）。
	su.notifyInSettings(addedNotice(cmd.Group))
	su.win.Show()
}

// appendNewCommand 把新命令接到列表末尾，分组跟第一栏当前路由走：
// 在某个分组里就归到那个分组，其余路由（全部命令、未分组、历史、设置）不分组。
func (su *settingsUI) appendNewCommand(cmd config.Command) config.Command {
	if g := su.routeGroup(); g != "" {
		cmd.Group = &g
	}
	su.a.settings.Commands = append(su.apply(), cmd)
	return cmd
}

func (su *settingsUI) routeGroup() string {
	g, ok := strings.CutPrefix(su.route.Peek(), "group:")
	if !ok {
		return ""
	}
	return g
}

func addedNotice(group *string) string {
	if group == nil {
		return "已新增到未分组，点「保存更改」后生效"
	}
	return "已新增到「" + *group + "」，点「保存更改」后生效"
}

// markSaved 记下已落盘的 settings.Commands，作为「未保存」的比对基准。
func (su *settingsUI) markSaved() {
	su.savedCmds = cloneCommands(su.a.settings.Commands)
}

// cloneCommands 深拷贝命令列表：Group 与 WorkingDirectory 是指针，只复制切片会和
// 内存里的工作副本共用，卡片一改基准就跟着变。
func cloneCommands(cmds []config.Command) []config.Command {
	if cmds == nil {
		return nil
	}
	out := make([]config.Command, len(cmds))
	for i, c := range cmds {
		if c.Group != nil {
			g := *c.Group
			c.Group = &g
		}
		if c.WorkingDirectory != nil {
			d := *c.WorkingDirectory
			c.WorkingDirectory = &d
		}
		out[i] = c
	}
	return out
}

// cardByID 按 id 找卡片；id 为空或不在列表里返回 nil。
func (su *settingsUI) cardByID(id string) *commandCard {
	if i := indexOfCommand(su.cards, id); i >= 0 {
		return su.cards[i]
	}
	return nil
}

// saveCard 只把这一条写盘：以磁盘快照打底，目标那条换成卡片当前值（新增行按卡片
// 当前顺序插进去），别的卡片改没改都不跟着落盘。没改动可存返回 false。
func (su *settingsUI) saveCard(id string) bool {
	c := su.cardByID(id)
	if c == nil || !su.cardDirty(c) {
		return false
	}
	st := su.a.settings
	st.Commands = su.commandsWith(id)
	if err := su.a.saveSettings(st); err != nil {
		notifyFail("保存失败", err.Error())
		return false
	}
	su.a.settings = st
	su.markSaved()
	// 重建窗口时卡片是从 a.settings.Commands 长的，这里得把别条未保存的编辑留在副本里。
	su.a.settings.Commands = su.apply()
	su.syncGroups()
	su.refreshDirty()
	return true
}

// commandsWith 是「保存当前条」要写盘的那张表：按卡片当前顺序排，目标那条用卡片
// 上的值，其余用磁盘快照里的原值，还没保存过的新增行不进表；磁盘上有而卡片里
// 没有的补在末尾，免得一次单条保存把它们从盘上抹掉。
func (su *settingsUI) commandsWith(id string) []config.Command {
	out := make([]config.Command, 0, len(su.cards)+1)
	seen := make(map[string]bool, len(su.cards))
	for _, c := range su.cards {
		seen[c.id] = true
		saved, ok := su.savedCmd(c.id)
		if c.id == id {
			out = append(out, commandOfCard(c, saved))
			continue
		}
		if ok {
			out = append(out, saved)
		}
	}
	for _, s := range su.savedCmds {
		if !seen[s.ID] {
			out = append(out, s)
		}
	}
	return out
}

// saveSelectedCard 是 ⌘S：只保存当前选中的那条，别条没保存的改动留在界面上。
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

// undoCard 把这一条退回磁盘上的样子；还没保存过的新增行没有「原样」，撤销就是把它
// 从列表里拿掉。别的命令的未保存改动不动。干净的条没东西可撤，返回 false。
func (su *settingsUI) undoCard(id string) bool {
	c := su.cardByID(id)
	if c == nil || !su.cardDirty(c) {
		return false
	}
	if saved, ok := su.savedCmd(id); ok {
		fillCard(c, saved)
		su.a.settings.Commands = su.apply()
		su.syncGroups()
		su.refreshDirty()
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
	su.a.settings.Commands = su.apply()
	if su.selCmd != nil && su.selCmd.Peek() == id {
		su.selectNearby(idx)
	}
	su.syncGroups()
	su.refreshDirty()
	return true
}

// selectNearby 在列表里第 i 张卡片没了以后选中补上位置的那条，没了就选前一条。
func (su *settingsUI) selectNearby(i int) {
	if su.selCmd == nil {
		return
	}
	switch {
	case len(su.cards) == 0:
		su.selCmd.Set("")
	case i >= len(su.cards):
		su.selCmd.Set(su.cards[len(su.cards)-1].id)
	default:
		su.selCmd.Set(su.cards[i].id)
	}
}

// fillCard 把磁盘上的一条命令回填到卡片，不重建窗口。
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

// commandSnap 是「未保存」比对用的命令快照：只取界面能改的字段。
// 分组只能从侧栏和拖拽改，改了就落盘，不进未保存比对。
// workingDirectory 按落盘规则归一（去空白、空串等于没有）。
type commandSnap struct {
	name, command, dir                        string
	notification, autoExecute, hidden, direct bool
}

func snapOfCommand(c config.Command) commandSnap {
	return commandSnap{
		name:         c.Name,
		command:      c.Command,
		dir:          strings.TrimSpace(deref(c.WorkingDirectory)),
		notification: c.Notification,
		autoExecute:  c.AutoExecute,
		hidden:       c.Hidden,
		direct:       c.DirectExecution,
	}
}

func snapOfCard(c *commandCard) commandSnap {
	return commandSnap{
		name:         c.name.Get(),
		command:      c.command.Get(),
		dir:          strings.TrimSpace(c.dir.Get()),
		notification: c.notify.Get(),
		autoExecute:  c.auto.Get(),
		hidden:       c.hidden.Get(),
		direct:       c.direct.Get(),
	}
}

// cardDirty 报告这张命令卡片和磁盘上那条不一样；磁盘上还没有的就是新增行。
func (su *settingsUI) cardDirty(c *commandCard) bool {
	// 先读信号：否则提前返回时「未保存」标记没有订阅任何信号，保存/撤销后不会消失。
	if su.rev != nil {
		su.rev.Get()
	}
	saved, ok := su.savedCmd(c.id)
	if !ok {
		return true
	}
	return snapOfCard(c) != snapOfCommand(saved)
}

// cardIsNew 报告这条命令还没写进磁盘（新增后没保存过）。
func (su *settingsUI) cardIsNew(c *commandCard) bool {
	if su.rev != nil {
		su.rev.Get()
	}
	_, ok := su.savedCmd(c.id)
	return !ok
}

func (su *settingsUI) savedCmd(id string) (config.Command, bool) {
	for _, c := range su.savedCmds {
		if c.ID == id {
			return c, true
		}
	}
	return config.Command{}, false
}

// listCards 是当前列表里的卡片：视图挂载时读信号，测试里直接看 cards。
func (su *settingsUI) listCards() []*commandCard {
	if su.cardsSig != nil {
		return su.cardsSig.Get()
	}
	return su.cards
}

// dirtyCount 数还有几条命令没保存（含没保存过的新增行）：侧栏那个数字就是它。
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

// dirty 报告有没有没保存的改动：关窗确认只看它，具体几条问 dirtyCount。
func (su *settingsUI) dirty() bool { return su.dirtyCount() > 0 }

// closeConfirmMessage 说清有几条命令没保存：数的是全局条数，不只是当前这条。
func (su *settingsUI) closeConfirmMessage() string {
	return "有 " + strconv.Itoa(su.dirtyCount()) + " 条命令的修改未保存，仍要关闭吗？"
}

// deleteCard 删除前确认，避免误删。走原生 NSAlert sheet，与旧版
// CommandInspectorView 的 .alert("删除命令？") 一致。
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
	if !su.deleteCommandAt(su.deleteIdx) {
		return
	}
	su.build()
	su.win.Show()
	notify("已删除")
}

// deleteCommandAt 删掉第 i 条命令并立即落盘：写的是磁盘快照去掉这条，别的卡片上的
// 未保存编辑只留在内存里。删的是还没保存过的新增行时磁盘原样不动。
func (su *settingsUI) deleteCommandAt(i int) bool {
	cards := su.listCards()
	if i < 0 || i >= len(cards) {
		return false
	}
	id := cards[i].id
	live := su.applyExcept(id)
	st := su.a.settings
	st.Commands = withoutID(su.savedCmds, id)
	if err := su.a.saveSettings(st); err != nil {
		notifyFail("保存失败", err.Error())
		return false
	}
	su.a.settings = st
	su.markSaved()
	su.a.settings.Commands = live
	su.refreshDirty()
	return true
}

// withoutID 从命令表里去掉指定 id 的那条。
func withoutID(cmds []config.Command, id string) []config.Command {
	out := make([]config.Command, 0, len(cmds))
	for _, c := range cmds {
		if c.ID != id {
			out = append(out, c)
		}
	}
	return out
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
	if err := su.a.saveSettings(st); err != nil {
		notifyFail("导入失败", err.Error())
		return
	}
	su.a.settings = st
	su.markSaved()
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
	st := su.a.settings
	st.Commands = su.apply()
	if err := config.SaveSettings(path, st); err != nil {
		notifyFail("导出失败", err.Error())
		return
	}
	notify("已导出 " + path)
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
