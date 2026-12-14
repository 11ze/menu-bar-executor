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

	// savedSnaps 是磁盘上最后保存的那份命令。dirty() 拿卡片当前值和它比：
	// 新增又删掉这类回到原样的操作就不算未保存。
	savedSnaps []commandSnap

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
	if a.settingsUI == nil || a.settingsUI.win == nil || !a.settingsUI.win.IsVisible() {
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
	if a.settingsUI.win == nil || !a.settingsUI.win.IsVisible() {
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
	if su.win != nil && su.win.IsVisible() {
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

// commit 把内存里的改动写盘，返回有没有写成功。
//
// 成功时不弹提示：提示归调用方（commitAndNotify）。「保存并关闭」那条路上
// 窗口紧接着就藏起来，弹了也没人看得见（见 status_toast.go 的寿命说明）。
// 失败仍在这里直接弹常驻红提示：只有这里知道是登录项还是写盘出的问题，
// 调用方没有第二处能说清。调用方据返回值决定要不要关窗——失败时窗口得
// 留着，否则那条红提示跟着窗口一起消失。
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

// commitAndNotify 保存并报告结果，给窗口还开着时的保存入口用：⌘S 和
// 「保存更改」都是这种。「保存并关闭」不走它——那条路上窗口马上就藏起来，
// 提示没人看得见（toast 计时照跑，几秒后静默过期），窗口关掉本身就是结果。
func (su *settingsUI) commitAndNotify() bool {
	if !su.commit() {
		return false
	}
	su.markPrefsSaved()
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

// markPrefsSaved 是「已落盘」的统一提示：设置分区的偏好项、以及窗口还开着
// 时的保存（commitAndNotify）都用它，措辞和时间格式只有一处。
func (su *settingsUI) markPrefsSaved() {
	notify("已保存 " + time.Now().Format("15:04:05"))
}

// prefsChanged 把设置分区的偏好项立刻落盘。设置分区没有保存按钮（commit 只在命令分区
// 和检查器里能触发），拨完开关不落盘等于什么都没发生。
// 只写这几项、不碰 Commands：检查器里未保存的编辑不能被顺带提交。
func (su *settingsUI) prefsChanged() {
	st := su.a.settings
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
	su.a.settings = st
	su.markPrefsSaved()
}

// saveCurrent 把 a.settings 原样写盘（不经过卡片合并），用于新增/删除后。
func (su *settingsUI) saveCurrent() {
	if err := su.a.saveSettings(su.a.settings); err != nil {
		notifyFail("保存失败", err.Error())
		return
	}
	// 内存里的 settings 已落盘（含新增/删除），比对基准跟上；
	// 卡片字段本身的改动仍由 dirty 相对基准比对负责。
	su.markSaved()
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
	su.savedSnaps = commandSnaps(su.a.settings.Commands)
}

// commandSnap 是「未保存」比对用的命令快照：只取界面能改的字段。
// 分组和 workingDirectory 按落盘规则归一（去空白、空串等于没有）。
type commandSnap struct {
	id, name, command, group, dir             string
	notification, autoExecute, hidden, direct bool
}

func snapOfCommand(c config.Command) commandSnap {
	return commandSnap{
		id:           c.ID,
		name:         c.Name,
		command:      c.Command,
		group:        strings.TrimSpace(deref(c.Group)),
		dir:          strings.TrimSpace(deref(c.WorkingDirectory)),
		notification: c.Notification,
		autoExecute:  c.AutoExecute,
		hidden:       c.Hidden,
		direct:       c.DirectExecution,
	}
}

func snapOfCard(c *commandCard) commandSnap {
	return commandSnap{
		id:           c.id,
		name:         c.name.Get(),
		command:      c.command.Get(),
		group:        strings.TrimSpace(c.group.Get()),
		dir:          strings.TrimSpace(c.dir.Get()),
		notification: c.notify.Get(),
		autoExecute:  c.auto.Get(),
		hidden:       c.hidden.Get(),
		direct:       c.direct.Get(),
	}
}

func commandSnaps(cmds []config.Command) []commandSnap {
	out := make([]commandSnap, len(cmds))
	for i, c := range cmds {
		out[i] = snapOfCommand(c)
	}
	return out
}

// dirty 报告界面上的命令和磁盘上最后保存的不一样（含顺序）。
// 跟已落盘快照比，不维护「改过没有」的标记：新增又删掉这种回到原样的操作
// 不该再提示未保存。
func (su *settingsUI) dirty() bool {
	// 先读信号：否则提前返回时「未保存」提示没有订阅任何信号，保存/还原后不会消失。
	if su.rev != nil {
		su.rev.Get()
	}
	cards := su.cards
	if su.cardsSig != nil {
		cards = su.cardsSig.Get()
	}
	if len(cards) != len(su.savedSnaps) {
		return true
	}
	for i, c := range cards {
		if snapOfCard(c) != su.savedSnaps[i] {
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
	if !su.deleteCommandAt(su.deleteIdx) {
		return
	}
	su.build()
	su.win.Show()
	notify("已删除，点「保存更改」后生效")
}

// deleteCommandAt 从内存里删掉第 i 条命令，其余卡片上的未保存编辑跟着留在内存里。
func (su *settingsUI) deleteCommandAt(i int) bool {
	cmds := su.apply()
	if i < 0 || i >= len(cmds) {
		return false
	}
	su.a.settings.Commands = append(cmds[:i:i], cmds[i+1:]...)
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
