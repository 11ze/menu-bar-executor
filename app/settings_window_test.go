package main

import (
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"menubar-executor/internal/config"
)

// 「未保存」提示依赖 dirty() 的订阅：pending 为 true 时也必须先读 rev/cardsSig，
// 否则保存或还原后提示不会消失。
func TestDirtyBadgeTracksPending(t *testing.T) {
	st := config.Settings{}
	su := &settingsUI{
		a:        &app{settings: st},
		rev:      ui.NewSignal(0),
		cardsSig: ui.NewSignalFunc([]*commandCard{}, func(a, b []*commandCard) bool { return false }),
	}
	dirty := ui.NewMemo(su.dirty)
	if dirty.Get() {
		t.Fatal("new settings should not be dirty")
	}

	su.pending = true
	su.refreshDirty()
	if !dirty.Get() {
		t.Fatal("pending change should mark dirty")
	}

	su.pending = false
	su.refreshDirty()
	if dirty.Get() {
		t.Fatal("clearing pending should clear the badge")
	}
}

func TestDirtyBadgeTracksFieldEdits(t *testing.T) {
	cmd := config.Command{ID: "a", Name: "one", Command: "echo one", Notification: true}
	st := config.Settings{Commands: []config.Command{cmd}}
	card := newCard(&cmd)
	su := &settingsUI{
		a:        &app{settings: st},
		cards:    []*commandCard{card},
		rev:      ui.NewSignal(0),
		cardsSig: ui.NewSignalFunc([]*commandCard{card}, func(a, b []*commandCard) bool { return false }),
	}
	dirty := ui.NewMemo(su.dirty)
	if dirty.Get() {
		t.Fatal("unchanged card should not be dirty")
	}

	card.name.Set("one edited")
	su.refreshDirty()
	if !dirty.Get() {
		t.Fatal("field edit should mark dirty")
	}

	// 保存后 settings 与卡片一致，提示要消失。
	st.Commands[0].Name = "one edited"
	su.a.settings = st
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
		status:        ui.NewSignal(""),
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
		status:        ui.NewSignal(""),
		cards:         []*commandCard{card},
		pending:       true,
		launchAtLogin: ui.NewSignal(true),
		inputSource:   ui.NewSignal("不切换"),
		inputIDs:      map[string]string{"不切换": ""},
	}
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
	if !su.pending {
		t.Error("落盘偏好不该清掉检查器的未保存标记")
	}
}

// 更新的两个开关归 updater 插件，不写 settings.json：点一下就得交给插件。
func TestSetAutoCheckPrefWritesOnlyChecks(t *testing.T) {
	a := newTestApp(t)
	calls := stubUpdatePrefs(t, true, false)
	su := &settingsUI{
		a:            a,
		status:       ui.NewSignal(""),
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
		status:       ui.NewSignal(""),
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
