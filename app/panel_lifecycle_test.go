package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"menubar-executor/internal/config"
	"menubar-executor/internal/history"
	"menubar-executor/internal/library"
	"menubar-executor/internal/palette"
	"menubar-executor/internal/runner"
)

type fakePanelWindow struct {
	visible bool
	bounds  mygo.Rectangle
	events  []string
}

func (w *fakePanelWindow) Show() {
	w.visible = true
	w.events = append(w.events, "show")
}

func (w *fakePanelWindow) Focus() {
	w.events = append(w.events, "focus")
}

func (w *fakePanelWindow) Hide() {
	w.visible = false
	w.events = append(w.events, "hide")
}

func (w *fakePanelWindow) IsVisible() bool        { return w.visible }
func (w *fakePanelWindow) Bounds() mygo.Rectangle { return w.bounds }
func (w *fakePanelWindow) SetSize(width, height int) {
	w.bounds.Width = width
	w.bounds.Height = height
}
func (w *fakePanelWindow) Update(fn func()) { fn() }

type scheduledTask struct {
	delay time.Duration
	fn    func()
}

type fakeClock struct {
	tasks []scheduledTask
}

func (c *fakeClock) after(d time.Duration, fn func()) {
	c.tasks = append(c.tasks, scheduledTask{delay: d, fn: fn})
}

func (c *fakeClock) flushAll() {
	for len(c.tasks) > 0 {
		batch := c.tasks
		c.tasks = nil
		for _, task := range batch {
			task.fn()
		}
	}
}

func newPanelControllerApp(t *testing.T, cmds []config.Command, order []string) (*app, *fakePanelWindow, *fakeClock) {
	t.Helper()
	a := newTestApp(t)
	seedTestSettings(a, config.Settings{Commands: cmds, GroupOrder: order})
	a.windowStates = newWindowStates(filepath.Join(t.TempDir(), "window-state.json"))
	a.history = history.Open(filepath.Join(t.TempDir(), "history.json"))
	a.query = ui.NewSignal("")
	a.model = ui.NewSignalFunc(palette.Model{}, modelEqual)
	a.sel = ui.NewSignal("")
	a.auto = ui.NewSignalFunc(map[string]autoState{}, func(x, y map[string]autoState) bool { return false })
	a.handles = map[string]*runner.Handle{}
	win := &fakePanelWindow{bounds: mygo.Rectangle{X: 100, Y: 200, Width: 640, Height: 420}}
	clk := &fakeClock{}
	a.panel = win
	a.sys.afterFunc = clk.after
	return a, win, clk
}

func TestPanelShowClearsQueryRebuildsAndGuardsAutoGenerations(t *testing.T) {
	cmds := []config.Command{
		{ID: "A1", Name: "磁盘状态", Command: "df -h", AutoExecute: true},
		{ID: "C2", Name: "部署", Command: "deploy"},
	}
	a, win, clk := newPanelControllerApp(t, cmds, nil)
	a.query.Set("部署")
	a.rebuild()

	var autoCallbacks []func(runner.Outcome)
	a.sys.runCommand = func(req runner.Command, onDone func(runner.Outcome)) *runner.Handle {
		autoCallbacks = append(autoCallbacks, onDone)
		return &runner.Handle{}
	}

	a.show()
	if got := a.query.Peek(); got != "" {
		t.Fatalf("show() 未清空搜索词: got %q", got)
	}
	if len(a.model.Peek().Items) != 2 {
		t.Fatalf("show() 应在清空搜索词后重建列表, items=%d", len(a.model.Peek().Items))
	}
	if !win.visible {
		t.Fatal("show() 应显示面板")
	}

	// 30ms 内快速 hide→show，前一次 30ms 定时器必须被代次丢弃，不能并发跑两次。
	a.hide()
	a.show()
	clk.flushAll()
	if len(autoCallbacks) != 1 {
		t.Fatalf("快速重开后只应启动 1 次自动执行, got %d", len(autoCallbacks))
	}
	if !a.auto.Peek()["A1"].Loading {
		t.Fatal("自动执行启动后应进入 Loading 态")
	}

	// 二次呼出并已进入 Loading 态后，旧会话迟到回调仍必须被 autoGen 拦截。
	firstCallback := autoCallbacks[0]
	a.hide()
	a.show()
	clk.flushAll()
	if len(autoCallbacks) != 2 || !a.auto.Peek()["A1"].Loading {
		t.Fatalf("第二轮应启动新自动执行并处于 Loading 态, callbacks=%d", len(autoCallbacks))
	}
	firstCallback(runner.Outcome{Success: true, Output: "stale"})
	if !a.auto.Peek()["A1"].Loading {
		t.Fatalf("旧会话迟到回调覆盖了新会话 Loading 态: %+v", a.auto.Peek()["A1"])
	}

	autoCallbacks[1](runner.Outcome{Success: true, Output: "  42% used\n"})
	if got := a.auto.Peek()["A1"]; got.Loading || got.Text != "42% used" || got.Full != "42% used" {
		t.Fatalf("当前会话完成态不对: %+v", got)
	}
}

func TestPanelHideSavesBoundsAndRestoresInputAfterHide(t *testing.T) {
	wantInput := "com.tencent.inputmethod.SCIM"
	currentInput := "com.apple.keylayout.ABC"
	a, win, clk := newPanelControllerApp(t, nil, nil)
	seedTestSettings(a, config.Settings{DefaultInputSource: &wantInput})
	var log []string
	a.sys.inputSourceCurrent = func() string { return currentInput }
	a.sys.inputSourceSelect = func(id string) error {
		currentInput = id
		log = append(log, "select:"+id)
		return nil
	}

	a.show()
	clk.tasks = nil
	log = append(log, "before-hide")
	a.hide()
	log = append(log, "after-hide-call")
	if win.visible {
		t.Fatal("hide() 后窗口应隐藏")
	}
	if slices.Contains(log, "select:com.apple.keylayout.ABC") {
		t.Fatalf("延时到达前过早恢复了输入法: %v", log)
	}

	states, err := a.windowStates.LoadWindowStates()
	if err != nil {
		t.Fatalf("LoadWindowStates: %v", err)
	}
	savedBounds, ok := states[paletteStateKey]
	if !ok || savedBounds.X != 100 || savedBounds.Y != 200 {
		t.Fatalf("hide() 未落盘窗口几何: ok=%v bounds=%+v", ok, savedBounds)
	}

	clk.flushAll()
	wantLog := []string{
		"select:" + wantInput,
		"before-hide",
		"after-hide-call",
		"select:com.apple.keylayout.ABC",
	}
	if !slices.Equal(log, wantLog) {
		t.Fatalf("输入法时序不对:\n got: %v\nwant: %v", log, wantLog)
	}
}

func TestOpenLibrarySelectedClosesPanelAndLocatesCommand(t *testing.T) {
	dev := "开发"
	cmds := []config.Command{
		{ID: "C1", Name: "构建", Command: "go build", Group: &dev},
		{ID: "C2", Name: "测试", Command: "go test", Group: &dev},
	}
	a, win, _ := newPanelControllerApp(t, cmds, []string{dev})
	a.sys.showSettingsWindow = func(su *settingsUI) { su.rebuildCardsFromState() }

	a.show()
	m := a.model.Peek()
	var secondKey string
	for _, it := range m.Items {
		if it.IsCommand() && it.Command.ID == "C2" {
			secondKey = itemKey(it)
		}
	}
	m.SelectedIndex = -1
	a.model.Set(m)
	a.sel.Set(secondKey)

	a.openLibrarySelected()

	if win.visible {
		t.Fatal("⌘E 打开命令库后必须关闭面板")
	}
	if a.settingsUI == nil {
		t.Fatal("settingsUI 未初始化")
	}
	if got := a.settingsUI.route.Peek(); got != library.GroupRoute(dev) {
		t.Fatalf("路由 = %+v, want group %q", got, dev)
	}
	if got := a.settingsUI.selCmd.Peek(); got != "C2" {
		t.Fatalf("选中命令 = %q, want C2", got)
	}
}

func TestHistoryRerunRecordsHistoryWithoutHidingPanel(t *testing.T) {
	a, win, _ := newPanelControllerApp(t, nil, nil)
	a.sys.runCommand = func(req runner.Command, onDone func(runner.Outcome)) *runner.Handle {
		onDone(runner.Outcome{Success: true, Output: "rerun ok"})
		return nil
	}
	a.show()

	su := newSettingsUI(a, library.HistoryRoute())
	rec := history.Record{
		ID:          "H1",
		CommandName: "构建",
		CommandText: "go build",
		ExecutedAt:  "2026-12-19T12:00:00Z",
		Success:     true,
	}
	tt := ui.NewTester(func() { su.histDetailFor(rec) }, 640, 560)
	defer tt.Close()
	tt.Frame()

	if err := tt.Click("重新执行"); err != nil {
		t.Fatalf("点击重新执行失败: %v", err)
	}
	if !win.visible {
		t.Fatal("历史重新执行不该附带关闭命令面板")
	}
	recs := a.history.Records()
	if len(recs) != 1 || recs[0].CommandName != "构建" || recs[0].Output != "rerun ok" {
		t.Fatalf("历史重新执行未写入执行历史: %+v", recs)
	}
}

func TestHotReloadSkipsDirtyLibraryAndRefreshesCleanLibrary(t *testing.T) {
	a, _, _ := newPanelControllerApp(t, []config.Command{diskCmd(idA, "V1")}, nil)
	if err := a.store.Replace(config.Settings{Commands: []config.Command{diskCmd(idA, "V1")}}); err != nil {
		t.Fatal(err)
	}
	su := newSettingsUI(a, library.AllRoute())
	a.settingsUI = su
	a.sys.settingsWindowVisible = func(*settingsUI) bool { return true }

	// 命令库有未保存编辑时，外部变更不得覆盖。
	su.cards[0].name.Set("未保存编辑")
	v2 := config.Settings{Commands: []config.Command{diskCmd(idA, "V2")}}
	if err := config.SaveSettings(a.settingsPath, v2); err != nil {
		t.Fatal(err)
	}
	future := time.Now().Add(2 * time.Second)
	if err := os.Chtimes(a.settingsPath, future, future); err != nil {
		t.Fatal(err)
	}
	a.reloadFromDisk()
	if got := su.cards[0].name.Peek(); got != "未保存编辑" {
		t.Fatalf("脏编辑被外部重载覆盖: got %q", got)
	}

	// 撤销未保存编辑后，下一次重载应自动刷新干净的命令库卡片。
	su.undoCard(idA)
	a.reloadFromDisk()
	if got := su.cards[0].name.Peek(); got != "V2" {
		t.Fatalf("干净的命令库未同步外部配置: got %q, want V2", got)
	}

	// 面板呼出触发 reloadSettingsIfChanged 时也应同步刷新干净的命令库。
	v3 := config.Settings{Commands: []config.Command{diskCmd(idA, "V3")}}
	if err := config.SaveSettings(a.settingsPath, v3); err != nil {
		t.Fatal(err)
	}
	future2 := future.Add(2 * time.Second)
	if err := os.Chtimes(a.settingsPath, future2, future2); err != nil {
		t.Fatal(err)
	}
	a.reloadSettingsIfChanged()
	if got := su.cards[0].name.Peek(); got != "V3" {
		t.Fatalf("reloadSettingsIfChanged 未刷新干净命令库: got %q, want V3", got)
	}
}
