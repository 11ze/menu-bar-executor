package main

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"menubar-executor/internal/config"
	"menubar-executor/internal/palette"
)

// 命令列表里的拖拽要真的改变顺序：卡片顺序就是面板顺序，也是持久化数据，
// 所以拖完 settings.Commands 与卡片要一起换序并落盘，不必再点「保存更改」。
func TestLibraryCommandDragReorders(t *testing.T) {
	a := newTestApp(t)
	a.settings = config.Settings{Commands: []config.Command{
		{ID: "C1", Name: "第一条", Command: "echo 1", Notification: true},
		{ID: "C2", Name: "第二条", Command: "echo 2", Notification: true},
		{ID: "C3", Name: "第三条", Command: "echo 3", Notification: true},
	}}
	su := newLibraryUI(a)

	tt := ui.NewTester(func() { su.commandsRoute() }, 820, 560)
	defer tt.Close()
	tt.Frame()

	from, ok := tt.Find("第一条")
	if !ok {
		t.Fatalf("找不到第一行, texts=%v", tt.Texts())
	}
	to, ok := tt.Find("第三条")
	if !ok {
		t.Fatalf("找不到第三行, texts=%v", tt.Texts())
	}
	// 落在第三行的下半区：挪到这里，即排到最后。
	tt.Drag(from.Center(), ui.Point{X: to.Center().X, Y: to.Y + to.H - 3})
	tt.Frame()

	want := []string{"C2", "C3", "C1"}
	if got := commandIDs(a.settings.Commands); !slices.Equal(got, want) {
		t.Fatalf("settings.Commands 顺序 = %v，想要 %v", got, want)
	}
	if got := cardIDs(su.cardsSig.Peek()); !slices.Equal(got, want) {
		t.Fatalf("卡片顺序 = %v，想要 %v", got, want)
	}
	saved, err := config.LoadSettings(a.settingsPath)
	if err != nil {
		t.Fatalf("读回 settings.json: %v", err)
	}
	if got := commandNames(saved.Commands); !slices.Equal(got, []string{"第二条", "第三条", "第一条"}) {
		t.Fatalf("落盘的顺序 = %v，想要 [第二条 第三条 第一条]", got)
	}
	if got := panelCommandNames(a.model.Peek().Items); !slices.Equal(got, []string{"第二条", "第三条", "第一条"}) {
		t.Fatalf("面板顺序 = %v，想要 [第二条 第三条 第一条]", got)
	}
}

// 拖到目标行的上半区是插到它前面：同一条命令往上拖不会跑到它后面。
func TestLibraryCommandDragAbove(t *testing.T) {
	a := newTestApp(t)
	a.settings = config.Settings{Commands: []config.Command{
		{ID: "C1", Name: "第一条", Command: "echo 1", Notification: true},
		{ID: "C2", Name: "第二条", Command: "echo 2", Notification: true},
		{ID: "C3", Name: "第三条", Command: "echo 3", Notification: true},
	}}
	su := newLibraryUI(a)

	tt := ui.NewTester(func() { su.commandsRoute() }, 820, 560)
	defer tt.Close()
	tt.Frame()

	from, ok := tt.Find("第三条")
	if !ok {
		t.Fatalf("找不到第三行, texts=%v", tt.Texts())
	}
	to, ok := tt.Find("第一条")
	if !ok {
		t.Fatalf("找不到第一行, texts=%v", tt.Texts())
	}
	tt.Drag(from.Center(), ui.Point{X: to.Center().X, Y: to.Y + 3})
	tt.Frame()

	want := []string{"C3", "C1", "C2"}
	if got := commandIDs(a.settings.Commands); !slices.Equal(got, want) {
		t.Fatalf("settings.Commands 顺序 = %v，想要 %v", got, want)
	}
}

// 拖拽只搬顺序：检查器里还没保存的字段编辑不能被顺带写盘，
// 否则用户在别处输了一半的名字会悄悄变成「已保存」。
func TestLibraryCommandDragKeepsUnsavedEdits(t *testing.T) {
	a := newTestApp(t)
	a.settings = config.Settings{Commands: []config.Command{
		{ID: "C1", Name: "第一条", Command: "echo 1", Notification: true},
		{ID: "C2", Name: "第二条", Command: "echo 2", Notification: true},
	}}
	su := newLibraryUI(a)
	su.cardsSig.Peek()[0].name.Set("改过的名字")

	tt := ui.NewTester(func() { su.commandsRoute() }, 820, 560)
	defer tt.Close()
	tt.Frame()

	from, ok := tt.Find("改过的名字")
	if !ok {
		t.Fatalf("找不到第一行, texts=%v", tt.Texts())
	}
	to, ok := tt.Find("第二条")
	if !ok {
		t.Fatalf("找不到第二行, texts=%v", tt.Texts())
	}
	tt.Drag(from.Center(), ui.Point{X: to.Center().X, Y: to.Y + to.H - 3})
	tt.Frame()

	// 顺序变了，但 C1 的名字还是落盘时的旧值。
	for _, c := range a.settings.Commands {
		if c.ID == "C1" && c.Name != "第一条" {
			t.Fatalf("拖拽把未保存的字段写进了 settings：C1.Name = %q", c.Name)
		}
	}
	if !su.dirty() {
		t.Fatal("拖拽后未保存的改名还在，应该仍然显示「未保存」")
	}
}

// 行的拖拽值同时是「拖进分组」的那条通道："c:<id>" 落到侧栏分组上换组，
// 不能被列表内排序顶掉。
func TestLibraryCommandDragToGroup(t *testing.T) {
	a := newTestApp(t)
	dev := "开发"
	a.settings = config.Settings{
		Commands: []config.Command{
			{ID: "C1", Name: "第一条", Command: "echo 1", Notification: true},
			{ID: "C2", Name: "第二条", Command: "echo 2", Notification: true},
		},
		GroupOrder: []string{dev},
	}
	su := newLibraryUI(a)
	su.syncGroups()

	tt := ui.NewTester(func() {
		ui.Row().Style(style.Of(style.Direction(style.Horizontal), style.Width(style.Fill), style.Height(style.Fill))).Children(func() {
			su.sidebarLib()
			su.commandsRoute()
		})
	}, 900, 560)
	defer tt.Close()
	tt.Frame()

	from, ok := tt.Find("第一条")
	if !ok {
		t.Fatalf("找不到命令行, texts=%v", tt.Texts())
	}
	to, ok := tt.Find(dev)
	if !ok {
		t.Fatalf("找不到侧栏分组, texts=%v", tt.Texts())
	}
	tt.Drag(from.Center(), to.Center())
	tt.Frame()

	if g := a.settings.Commands[0].Group; g == nil || *g != dev {
		t.Fatalf("拖到分组后 Group = %v，想要 %q", g, dev)
	}
}

// 面板先按分组、再按组内顺序排，所以跨组落点只改全局顺序的话面板一点不动。
// 拖到别的分组的命令上，就把它并进那个分组：面板顺序才真的跟着变。
func TestLibraryCommandDragAcrossGroups(t *testing.T) {
	a := newTestApp(t)
	dev, ops := "开发", "运维"
	a.settings = config.Settings{
		Commands: []config.Command{
			{ID: "C1", Name: "第一条", Command: "echo 1", Notification: true, Group: &dev},
			{ID: "C2", Name: "第二条", Command: "echo 2", Notification: true, Group: &ops},
		},
		GroupOrder: []string{dev, ops},
	}
	su := newLibraryUI(a)
	su.syncGroups()

	tt := ui.NewTester(func() { su.commandsRoute() }, 820, 560)
	defer tt.Close()
	tt.Frame()

	from, ok := tt.Find("第一条")
	if !ok {
		t.Fatalf("找不到第一行, texts=%v", tt.Texts())
	}
	to, ok := tt.Find("第二条")
	if !ok {
		t.Fatalf("找不到第二行, texts=%v", tt.Texts())
	}
	// 落在第二行的下半区：排在它后面，跨组落点才有可观察的变化。
	tt.Drag(from.Center(), ui.Point{X: to.Center().X, Y: to.Y + to.H - 3})
	tt.Frame()

	if got := commandIDs(a.settings.Commands); !slices.Equal(got, []string{"C2", "C1"}) {
		t.Fatalf("settings.Commands 顺序 = %v，想要 [C2 C1]", got)
	}
	for _, c := range a.settings.Commands {
		if c.Group == nil || *c.Group != ops {
			t.Fatalf("%s 的分组 = %v，想要 %q", c.ID, c.Group, ops)
		}
	}
	if got := panelCommandNames(a.model.Peek().Items); !slices.Equal(got, []string{"第二条", "第一条"}) {
		t.Fatalf("面板顺序 = %v，想要 [第二条 第一条]", got)
	}
}

// newLibraryUI 造一个能渲染命令分区的 settingsUI：卡片与 settings 一一对应，
// 面板重建需要的信号也在。
func newLibraryUI(a *app) *settingsUI {
	cards := make([]*commandCard, 0, len(a.settings.Commands))
	for i := range a.settings.Commands {
		cards = append(cards, newCard(&a.settings.Commands[i]))
	}
	a.query = ui.NewSignal("")
	a.model = ui.NewSignalFunc(palette.Model{}, modelEqual)
	a.sel = ui.NewSignal("")
	return &settingsUI{
		a:                a,
		cards:            cards,
		cardsSig:         ui.NewSignalFunc(cards, nil),
		groups:           ui.NewSignalFunc([]string(nil), nil),
		groupVisible:     map[string]*ui.Signal[bool]{},
		ungroupedVisible: ui.NewSignal(true),
		route:            ui.NewSignal("all"),
		selCmd:           ui.NewSignal(""),
		listQ:            ui.NewSignal(""),
		rev:              ui.NewSignal(0),
	}
}

func commandIDs(cmds []config.Command) []string {
	out := make([]string, len(cmds))
	for i, c := range cmds {
		out[i] = c.ID
	}
	return out
}

func cardIDs(cards []*commandCard) []string {
	out := make([]string, len(cards))
	for i, c := range cards {
		out[i] = c.id
	}
	return out
}

func commandNames(cmds []config.Command) []string {
	out := make([]string, len(cmds))
	for i, c := range cmds {
		out[i] = c.Name
	}
	return out
}

func panelCommandNames(items []palette.Item) []string {
	var out []string
	for _, it := range items {
		if it.IsCommand() {
			out = append(out, it.Command.Name)
		}
	}
	return out
}
