package main

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"menubar-executor/internal/config"
	"menubar-executor/internal/history"
)

// 命令库列表搜索使用原生 ui.SearchField：支持动态占位，且有内容时由框架提供 Clear 按钮，
// 点击后清空查询并保持焦点。
func TestLibrarySearchUsesNativeSearchField(t *testing.T) {
	a := newTestApp(t)
	dev := "开发"
	cmds := []config.Command{
		{ID: "C1", Name: "拉取代码", Command: "git pull", Group: &dev},
	}
	cards := []*commandCard{newCard(&cmds[0])}
	su := &settingsUI{
		a:        a,
		cards:    cards,
		cardsSig: ui.NewSignalFunc(cards, nil),
		groups:   ui.NewSignalFunc([]string{dev}, nil),
		route:    ui.NewSignal("all"),
		selCmd:   ui.NewSignal("C1"),
		listQ:    ui.NewSignal("git"),
		rev:      ui.NewSignal(0),
	}

	tt := ui.NewTester(func() { su.commandsRoute() }, 820, 560)
	defer tt.Close()
	tt.Frame()

	if err := tt.Focus("搜索命令"); err != nil {
		t.Fatal(err)
	}
	clear, ok := tt.AccessByRole(ui.RoleButton, "Clear")
	if !ok {
		t.Fatalf("命令库搜索框应使用原生 ui.SearchField 的 Clear 按钮，未找到")
	}
	tt.ClickAt(clear.Bounds.Center())
	tt.Frame()

	if got := su.listQ.Get(); got != "" {
		t.Fatalf("点 Clear 后 listQ = %q，想要空", got)
	}
	if !tt.Focused("搜索命令") {
		t.Fatal("点 Clear 后焦点应留在命令库搜索框")
	}
}

// 侧栏导航使用线性 SVG 图标，不再混用旧版 Unicode 字符图标。
func TestLibrarySidebarUsesSvgIconsNotUnicodeGlyphs(t *testing.T) {
	a := newTestApp(t)
	su := &settingsUI{
		a:                a,
		route:            ui.NewSignal("all"),
		groups:           ui.NewSignalFunc([]string{"Git"}, nil),
		groupVisible:     map[string]*ui.Signal[bool]{"Git": ui.NewSignal(true)},
		ungroupedVisible: ui.NewSignal(true),
	}

	tt := ui.NewTester(func() { su.sidebarLib() }, 240, 560)
	defer tt.Close()
	tt.Frame()

	for _, legacy := range []string{"›_", "◷", "☰"} {
		if hasText(tt, legacy) {
			t.Errorf("侧栏仍渲染旧版字符图标 %q, texts=%v", legacy, tt.Texts())
		}
	}
	for _, want := range []string{"全部命令", "执行历史", "设置"} {
		if !hasText(tt, want) {
			t.Errorf("侧栏缺少导航项 %q, texts=%v", want, tt.Texts())
		}
	}
}

// 历史详情有输出时提供「复制输出」按钮并写入剪贴板；无输出时不显示。
func TestHistoryDetailCopyOutput(t *testing.T) {
	var copied string
	origCopy := copyToClipboard
	copyToClipboard = func(text string) { copied = text }
	t.Cleanup(func() { copyToClipboard = origCopy })

	su := &settingsUI{a: newTestApp(t)}
	rec := history.Record{
		ID:          "H1",
		CommandName: "查看改动",
		CommandText: "git status -sb",
		Success:     true,
		Output:      "## main\n M app/main.go",
		ExecutedAt:  "2026-12-13T05:00:00Z",
	}
	tt := ui.NewTester(func() { su.histDetailFor(rec) }, 640, 560)
	defer tt.Close()
	tt.Frame()

	if err := tt.Click("复制输出"); err != nil {
		t.Fatalf("点击复制输出失败: %v", err)
	}
	if copied != rec.Output {
		t.Fatalf("剪贴板内容 = %q，想要 %q", copied, rec.Output)
	}

	emptyRec := history.Record{
		ID:          "H2",
		CommandName: "无输出命令",
		CommandText: "true",
		Success:     true,
		Output:      "",
		ExecutedAt:  "2026-12-13T05:00:00Z",
	}
	tt2 := ui.NewTester(func() { su.histDetailFor(emptyRec) }, 640, 560)
	defer tt2.Close()
	tt2.Frame()
	if hasText(tt2, "复制输出") {
		t.Fatalf("无输出时不应显示复制输出按钮, texts=%v", tt2.Texts())
	}
}

// 侧栏分组行应提供可见的「编辑分组」按钮（⋯），点击即可展开重命名/显隐/排序/删除菜单，
// 不必靠猜右键才发现分组可编辑。
func TestLibrarySidebarGroupHasVisibleEditMenuButton(t *testing.T) {
	a := newTestApp(t)
	git := "Git"
	a.settings = config.Settings{
		Commands:   []config.Command{{ID: "C1", Name: "查看改动", Command: "git status", Group: &git}},
		GroupOrder: []string{git},
	}
	su := &settingsUI{
		a:                a,
		route:            ui.NewSignal("all"),
		groups:           ui.NewSignalFunc([]string{git}, nil),
		groupVisible:     map[string]*ui.Signal[bool]{git: ui.NewSignal(true)},
		ungroupedVisible: ui.NewSignal(true),
		rev:              ui.NewSignal(0),
	}

	tt := ui.NewTester(func() { su.sidebarLib() }, 240, 560)
	defer tt.Close()
	tt.Frame()

	if err := tt.Click("编辑分组 Git"); err != nil {
		t.Fatalf("点击「编辑分组 Git」按钮失败: %v", err)
	}
	tt.Frame()

	for _, item := range []string{"重命名分组…", "隐藏分组", "上移", "下移", "删除分组"} {
		if !hasText(tt, item) {
			t.Errorf("点击分组编辑按钮后菜单缺少 %q, texts=%v", item, tt.Texts())
		}
	}
	if got := su.route.Get(); got != "all" {
		t.Errorf("点击 ⋯ 编辑按钮不该顺带切走当前路由: got=%q want=all", got)
	}
}

// 命令编辑页不再有分组字段（分组从侧栏、拖拽和「新增命令」归组管）；
// 工作目录独占一行，宽度跟命令名称、命令内容一样满宽。
func TestInspectorDropsGroupFieldAndDirSpansFullWidth(t *testing.T) {
	_, su := savedLibraryUI(t, diskCmd(idA, ""))
	c := su.cards[0]
	tt := ui.NewTester(func() { su.inspectorFor(c) }, 512, 620)
	defer tt.Close()
	tt.Frame()

	if hasText(tt, "分组") {
		t.Errorf("命令编辑页仍渲染「分组」标签, texts=%v", tt.Texts())
	}
	for _, n := range tt.AccessAll() {
		if n.Name == "选择或输入分组" || n.Placeholder == "选择或输入分组" {
			t.Errorf("命令编辑页仍有分组输入框: %+v", n)
		}
	}

	named := func(n ui.AccessInfo, label string) bool {
		return n.Name == label || n.Placeholder == label
	}
	widths := map[string]float32{}
	for _, n := range tt.AccessAll() {
		switch {
		case named(n, "例如：启动 Docker 服务"):
			widths["命令名称"] = n.Bounds.W
		case named(n, "~ 或绝对路径"):
			widths["工作目录"] = n.Bounds.W
		case n.Multiline && n.Value == c.command.Peek():
			widths["命令内容"] = n.Bounds.W
		}
	}
	for _, field := range []string{"命令名称", "命令内容", "工作目录"} {
		if widths[field] <= 0 {
			t.Fatalf("%s 输入框没找到, widths=%v", field, widths)
		}
	}
	if widths["工作目录"] != widths["命令名称"] || widths["工作目录"] != widths["命令内容"] {
		t.Errorf("工作目录宽度 %v，应跟命令名称 %v、命令内容 %v 一样",
			widths["工作目录"], widths["命令名称"], widths["命令内容"])
	}
}
