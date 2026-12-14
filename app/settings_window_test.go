package main

import (
	"errors"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"menubar-executor/internal/config"
)

// 「未保存」提示依赖 dirty() 的订阅：基准变了也要重新判断，
// 否则新增又删掉回到原样后提示不会消失。
func TestDirtyTracksBaseline(t *testing.T) {
	su := &settingsUI{
		a:        &app{settings: config.Settings{}},
		rev:      ui.NewSignal(0),
		cardsSig: ui.NewSignalFunc([]*commandCard{}, func(a, b []*commandCard) bool { return false }),
	}
	su.markSaved()
	dirty := ui.NewMemo(su.dirty)
	if dirty.Get() {
		t.Fatal("new settings should not be dirty")
	}

	cmd := config.Command{ID: "n", Name: "新命令", Command: "echo hi", Notification: true}
	su.a.settings.Commands = append(su.a.settings.Commands, cmd)
	su.cards = []*commandCard{newCard(&cmd)}
	su.cardsSig.Set(su.cards)
	su.refreshDirty()
	if !dirty.Get() {
		t.Fatal("多出一条命令应算未保存")
	}

	su.a.settings.Commands = nil
	su.cards = nil
	su.cardsSig.Set(nil)
	su.refreshDirty()
	if dirty.Get() {
		t.Fatal("回到磁盘原样后不该再算未保存")
	}
}

func TestDirtyTracksFieldEdits(t *testing.T) {
	cmd := config.Command{ID: "a", Name: "one", Command: "echo one", Notification: true}
	st := config.Settings{Commands: []config.Command{cmd}}
	card := newCard(&cmd)
	su := &settingsUI{
		a:        &app{settings: st},
		cards:    []*commandCard{card},
		rev:      ui.NewSignal(0),
		cardsSig: ui.NewSignalFunc([]*commandCard{card}, func(a, b []*commandCard) bool { return false }),
	}
	su.markSaved()
	dirty := ui.NewMemo(su.dirty)
	if dirty.Get() {
		t.Fatal("unchanged card should not be dirty")
	}

	card.name.Set("one edited")
	su.refreshDirty()
	if !dirty.Get() {
		t.Fatal("field edit should mark dirty")
	}

	// 保存后基准跟上卡片当前值，提示要消失。
	st.Commands[0].Name = "one edited"
	su.a.settings = st
	su.markSaved()
	su.refreshDirty()
	if dirty.Get() {
		t.Fatal("saved settings should clear the badge")
	}
}

// 搜索范围跟着侧栏路由走：在分组/未分组里搜只能命中该范围，
// 「全部命令」才跨组搜。回归旧行为（搜索时忽略分组）会让用户在分组里
// 搜出别的分组的同名命令，改错对象。
func TestVisibleCardsSearchFollowsRoute(t *testing.T) {
	dev, test := "开发", "测试"
	cmds := []config.Command{
		{ID: "a", Name: "Git 拉取", Command: "git pull", Group: &dev},
		{ID: "b", Name: "Git 状态", Command: "git status", Group: &test},
		{ID: "c", Name: "Git 清理", Command: "git clean -fd"},
	}
	cards := make([]*commandCard, 0, len(cmds))
	for i := range cmds {
		cards = append(cards, newCard(&cmds[i]))
	}
	su := &settingsUI{
		a:        &app{settings: config.Settings{Commands: cmds}},
		cards:    cards,
		route:    ui.NewSignal("all"),
		listQ:    ui.NewSignal(""),
		rev:      ui.NewSignal(0),
		cardsSig: ui.NewSignalFunc(cards, func(a, b []*commandCard) bool { return false }),
	}
	ids := func() string {
		var out []string
		for _, c := range su.visibleCards() {
			out = append(out, c.id)
		}
		return strings.Join(out, ",")
	}

	cases := []struct {
		route, query, want string
	}{
		{"all", "", "a,b,c"},
		{"all", "git", "a,b,c"},
		{"all", "开发", "a"}, // 全部命令里也能按分组名找
		{"group:开发", "", "a"},
		{"group:开发", "git", "a"},
		{"group:开发", "clean", ""}, // 别组的命中不能串进来
		{"ungrouped", "", "c"},
		{"ungrouped", "git", "c"},
		{"ungrouped", "开发", ""}, // 未分组范围里不按分组名匹配
	}
	for _, c := range cases {
		su.route.Set(c.route)
		su.listQ.Set(c.query)
		if got := ids(); got != c.want {
			t.Errorf("route=%s query=%q: got %q, want %q", c.route, c.query, got, c.want)
		}
	}

	su.route.Set("group:开发")
	su.listQ.Set("git")
	if got := su.listTitle(); got != "「开发」搜索结果" {
		t.Errorf("listTitle = %q, want 「开发」搜索结果", got)
	}
	if got := su.listPlaceholder(); got != "在「开发」中搜索" {
		t.Errorf("listPlaceholder = %q, want 在「开发」中搜索", got)
	}
	su.route.Set("ungrouped")
	if got := su.listPlaceholder(); got != "在「未分组」中搜索" {
		t.Errorf("listPlaceholder = %q, want 在「未分组」中搜索", got)
	}
	su.route.Set("all")
	su.listQ.Set("")
	if got := su.listTitle(); got != "全部命令" {
		t.Errorf("listTitle = %q, want 全部命令", got)
	}
	if got := su.listPlaceholder(); got != "搜索全部命令" {
		t.Errorf("listPlaceholder = %q, want 搜索全部命令", got)
	}
}

// 旧配置存的是输入法父项 ID 时，下拉要显示对应的模式项，不能误报“不切换”。
func TestMatchInputName(t *testing.T) {
	ids := map[string]string{
		"不切换":   "",
		"ABC":   "com.apple.keylayout.ABC",
		"微信输入法": "com.tencent.inputmethod.wetype.pinyin",
	}
	cases := []struct {
		saved string
		want  string
	}{
		{"com.tencent.inputmethod.wetype", "微信输入法"},
		{"com.tencent.inputmethod", "微信输入法"}, // 更上层的父项也对到模式项
		{"com.apple.other", ""},
		{"com.apple.keylayout.ABC", ""}, // 已在列表里的 ID 不用回退
	}
	for _, c := range cases {
		if got := matchInputName(c.saved, ids); got != c.want {
			t.Errorf("matchInputName(%q) = %q, want %q", c.saved, got, c.want)
		}
	}
}

// 脚本 --settings 启动后命令库窗口一直存在，而 mygo 的 Quit 会先逐个关闭窗口：
// 只要有一个窗口 PreventDefault，整个退出就被取消（窗口留在屏幕上、进程不退）。
// 命令库窗口因此在退出流程中必须放行关闭。
func TestSettingsCloseAllowsQuit(t *testing.T) {
	a := &app{}
	a.quitting.Store(true)
	su := &settingsUI{a: a}
	e := &mygo.CloseEvent{}
	su.handleClose(e)
	if e.DefaultPrevented() {
		t.Fatal("退出流程中命令库窗口必须允许关闭，否则应用退不掉")
	}
	if su.win != nil {
		t.Error("退出时不应保留窗口引用，否则再次打开会用到已销毁的窗口")
	}

	// 非退出时保持原行为：拦下关闭，改走 requestClose（有未保存改动要先问）。
	su = &settingsUI{a: &app{}}
	e = &mygo.CloseEvent{}
	su.handleClose(e)
	if !e.DefaultPrevented() {
		t.Fatal("非退出时应拦下关闭并走 requestClose")
	}
}

// 分组「上移/下移」只改 GroupOrder：检查器里未保存的字段编辑不能被顺带提交，
// 否则用户点一次排序就把没确认的内容写进了配置。
func TestReorderGroupKeepsUnappliedEdits(t *testing.T) {
	dev, test := "开发", "测试"
	st := config.Settings{
		Commands: []config.Command{
			{ID: "a", Name: "one", Command: "echo one", Group: &dev},
			{ID: "b", Name: "two", Command: "echo two", Group: &test},
		},
		GroupOrder: []string{"开发", "测试"},
	}
	// 卡片上有未保存的编辑，reorderGroup 不应把它带进 Commands。
	card := newCard(&st.Commands[0])
	card.name.Set("one edited")

	if !reorderGroup(&st, "测试", -1) {
		t.Fatal("下移之后顺序应发生变化")
	}
	if got := strings.Join(st.GroupOrder, ","); got != "测试,开发" {
		t.Errorf("GroupOrder = %q, want 测试,开发", got)
	}
	if st.Commands[0].Name != "one" || st.Commands[0].Group == nil || *st.Commands[0].Group != "开发" {
		t.Errorf("排序不该改 Commands: %+v", st.Commands[0])
	}

	// 已经在最前面的组再上移：顺序不变。
	if reorderGroup(&st, "测试", -1) {
		t.Errorf("边界上移不该改变顺序: %v", st.GroupOrder)
	}
}

// 设置分区的偏好项没有保存按钮：拨完开关必须立刻落盘。
// 之前只有 commit() 写这些字段，而 commit() 只从命令分区和检查器触发，
// 切开关等于什么都没发生（系统登录项也不会注册）。
func TestPrefsPersistImmediately(t *testing.T) {
	a := newTestApp(t)
	applied := stubLoginItem(t, false, nil)
	su := &settingsUI{
		a:             a,
		launchAtLogin: ui.NewSignal(false),
		inputSource:   ui.NewSignal("不切换"),
		inputIDs:      map[string]string{"不切换": "", "ABC": "com.apple.keylayout.ABC"},
	}
	// 用户在设置分区拨开关、选中输入法。
	su.launchAtLogin.Set(true)
	su.inputSource.Set("ABC")
	su.prefsChanged()

	if len(*applied) != 1 || !(*applied)[0] {
		t.Fatalf("登录时启动必须同步到系统，实际调用: %v", *applied)
	}
	saved, err := config.LoadSettings(a.settingsPath)
	if err != nil {
		t.Fatalf("LoadSettings: %v", err)
	}
	if !saved.LaunchAtLogin {
		t.Errorf("开关必须落盘: launchAtLogin=%v", saved.LaunchAtLogin)
	}
	if saved.DefaultInputSource == nil || *saved.DefaultInputSource != "com.apple.keylayout.ABC" {
		t.Errorf("输入法必须落盘: %v", saved.DefaultInputSource)
	}
}

// 偏好项落盘只写这几项：检查器里没保存的编辑不能被顺带提交，
// 也不能把「未保存」标记抹掉。
func TestPrefsChangedKeepsUnsavedCardEdits(t *testing.T) {
	a := newTestApp(t)
	a.settings.Commands = []config.Command{{ID: "a", Name: "one", Command: "echo one"}}
	stubLoginItem(t, false, nil)
	card := newCard(&a.settings.Commands[0])
	card.name.Set("one edited")
	su := &settingsUI{
		a:             a,
		cards:         []*commandCard{card},
		launchAtLogin: ui.NewSignal(true),
		inputSource:   ui.NewSignal("不切换"),
		inputIDs:      map[string]string{"不切换": ""},
	}
	su.markSaved()
	su.prefsChanged()

	saved, err := config.LoadSettings(a.settingsPath)
	if err != nil {
		t.Fatalf("LoadSettings: %v", err)
	}
	if len(saved.Commands) != 1 || saved.Commands[0].Name != "one" {
		t.Errorf("不该提交检查器里未保存的编辑: %+v", saved.Commands)
	}
	if !saved.LaunchAtLogin {
		t.Error("登录时启动应落盘")
	}
	if !su.dirty() {
		t.Error("落盘偏好不该清掉检查器的未保存标记")
	}
}

// 更新的两个开关归 updater 插件，不写 settings.json：点一下就得交给插件。
func TestSetAutoCheckPrefWritesOnlyChecks(t *testing.T) {
	a := newTestApp(t)
	calls := stubUpdatePrefs(t, true, false)
	su := &settingsUI{
		a:            a,
		autoCheck:    ui.NewSignal(false),
		autoDownload: ui.NewSignal(false),
	}
	su.setAutoCheckPref()

	if len(calls.checks) != 1 || calls.checks[0] {
		t.Errorf("自动检查更新应交给插件，实际调用: %v", calls.checks)
	}
	// 这一项可能只是界面上的旧值：别顺手把用户在更新窗口里改的自动下载盖回去。
	if len(calls.downloads) != 0 {
		t.Errorf("拨自动检查不该碰自动下载，实际调用: %v", calls.downloads)
	}
}

// 对称的另一半：拨自动下载不能反过来覆盖自动检查。
func TestSetAutoDownloadPrefWritesOnlyDownloads(t *testing.T) {
	a := newTestApp(t)
	calls := stubUpdatePrefs(t, true, false)
	su := &settingsUI{
		a:            a,
		autoCheck:    ui.NewSignal(false),
		autoDownload: ui.NewSignal(true),
	}
	su.setAutoDownloadPref()

	if len(calls.downloads) != 1 || !calls.downloads[0] {
		t.Errorf("自动下载更新应交给插件，实际调用: %v", calls.downloads)
	}
	if len(calls.checks) != 0 {
		t.Errorf("拨自动下载不该碰自动检查，实际调用: %v", calls.checks)
	}
}

// 「保存并关闭」靠 commit 的返回值决定要不要关窗。保存没成功还关，
// 失败提示会跟着窗口一起消失，用户以为改动存上了。
func TestCommitReportsWhetherItSaved(t *testing.T) {
	stubLoginItem(t, false, nil)
	if !bareSettingsUI(newTestApp(t)).commit() {
		t.Fatal("保存成功却报失败")
	}

	broken := newTestApp(t)
	broken.settingsErr = errors.New("settings.json 无法解析")
	if bareSettingsUI(broken).commit() {
		t.Error("保存失败却报成功：调用方会照样关掉窗口")
	}
}

// 「保存并关闭」写不成功就得留住窗口：失败提示只在窗口里看得见，
// 关掉等于什么都没说，用户还会以为改动存上了。
func TestCloseKeepsWindowWhenSaveFails(t *testing.T) {
	stubLoginItem(t, false, nil)
	broken := newTestApp(t)
	broken.settingsErr = errors.New("settings.json 无法解析")
	if bareSettingsUI(broken).applyCloseChoice(0) {
		t.Error("保存失败还是把窗口关了")
	}
	if bareSettingsUI(newTestApp(t)).applyCloseChoice(0) != true {
		t.Error("保存成功却没关窗")
	}
	if bareSettingsUI(newTestApp(t)).applyCloseChoice(2) {
		t.Error("点取消不该关窗")
	}
}

// bareSettingsUI 造一个只够跑 commit 的 settingsUI：信号齐、窗口与卡片列表
// 为空，因此不会碰到真实窗口。
func bareSettingsUI(a *app) *settingsUI {
	return &settingsUI{
		a:             a,
		launchAtLogin: ui.NewSignal(false),
		inputSource:   ui.NewSignal(""),
		rev:           ui.NewSignal(0),
	}
}

// savedToast 找出画面里的「已保存」提示，返回它的文本。
func savedToast(tt *ui.Tester) (string, bool) {
	for _, x := range tt.Texts() {
		if strings.HasPrefix(x, "已保存 ") {
			return x, true
		}
	}
	return "", false
}

// 关窗那一刻的提示没人看得见：窗口隐藏后 toast 看不到，计时照跑，几秒后静默
// 过期，再打开窗口也没有了（见 status_toast.go）。所以「保存并关闭」写盘成功
// 就不该弹提示——窗口关掉本身就是结果。
func TestCloseChoiceDoesNotToastOnSave(t *testing.T) {
	stubLoginItem(t, false, nil)
	su := bareSettingsUI(newTestApp(t))
	tt := ui.NewTester(func() {
		ui.Button("保存并关闭").OnClick(func() { su.applyCloseChoice(0) })
	}, 400, 200)
	defer tt.Close()
	tt.Frame()

	if err := tt.Click("保存并关闭"); err != nil {
		t.Fatalf("点保存并关闭: %v", err)
	}
	tt.Frame()
	if msg, ok := savedToast(tt); ok {
		t.Errorf("关窗时弹了没人看得见的提示: %q", msg)
	}
}

// 窗口还开着的时候保存必须给反馈，否则不知道存上没有。点的是底栏那个真按钮，
// 不是直接调函数，这样「按钮绑到哪个回调」也一起被盯住。
func TestSaveChangesButtonToasts(t *testing.T) {
	a, su := savedLibraryUI(t, diskCmd(idA, "试跑用"))
	card := su.cards[0]
	card.name.Set("改过的名字")
	tt := ui.NewTester(func() { su.inspectorFor(card) }, 512, 620)
	defer tt.Close()
	tt.Frame()

	if err := tt.Click("保存更改"); err != nil {
		t.Fatalf("点保存更改: %v", err)
	}
	tt.Frame()
	if _, ok := savedToast(tt); !ok {
		t.Error("保存成功没有提示")
	}
	if got := loadCommands(t, a); len(got) != 1 || got[0].Name != "改过的名字" {
		t.Errorf("磁盘 = %+v，想要点按钮后落盘当前条", got)
	}
}

// 「写盘不弹成功提示、提示归调用方」是这条体验的骨架：关窗路径紧跟 Hide，
// 谁把成功提示塞回 commit，那条提示就永远没人看见（见 status_toast.go 的
// 寿命说明）。失败提示相反——只有 commit 知道是登录项还是写盘出错，留在那里。
func TestCommitDoesNotToast(t *testing.T) {
	body := stripCommentLines(funcBody(t, "settings_window.go", "func (su *settingsUI) commit() bool {"))
	for _, no := range []string{`notify("`, "markPrefsSaved("} {
		if strings.Contains(body, no) {
			t.Errorf("commit 里又出现了 %s：成功提示要由调用方发，关窗那条路会把它吞掉", no)
		}
	}
	if !strings.Contains(body, "notifyFail(") {
		t.Error("commit 不再自己弹失败提示：关窗路径会连提示一起藏掉")
	}

	saveKey := stripCommentLines(funcBody(t, "library.go", "func (su *settingsUI) shortcuts() {"))
	if !strings.Contains(saveKey, "su.saveSelectedCard()") {
		t.Error("⌘S 没走 saveSelectedCard：保存完不会有反馈，还会替别的命令落盘")
	}
}

// addCommand 会被面板空态的「添加命令」调用，那时 ui.Current 是面板：裸 notify
// 会把「点『保存更改』后生效」发到面板上，用户一点命令库面板就失焦隐藏，提示
// 跟着没了。所以它必须发到命令库窗口自己的上下文（见 notifyInSettings）。
func TestAddCommandNotifiesInItsOwnWindow(t *testing.T) {
	body := stripCommentLines(funcBody(t, "settings_window.go", "func (su *settingsUI) addCommand() {"))
	if !strings.Contains(body, "su.notifyInSettings(") {
		t.Error("addCommand 没走 notifyInSettings：从面板触发时提示会落在面板上")
	}
}
