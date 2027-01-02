package main

import (
	"fmt"
	"image"
	"testing"

	"github.com/egoist/mygo/ui"

	"menubar-executor/internal/config"
	"menubar-executor/internal/history"
	"menubar-executor/internal/library"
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
		state:    library.New(config.Settings{Commands: cmds, GroupOrder: []string{dev}}),
		cards:    cards,
		cardsSig: ui.NewSignalFunc(cards, nil),
		groups:   ui.NewSignalFunc([]string{dev}, nil),
		route:    ui.NewSignal(library.AllRoute()),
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
	seedTestSettings(a, config.Settings{GroupOrder: []string{"Git"}})
	su := newSettingsUI(a, library.AllRoute())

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
	a := newTestApp(t)
	var copied string
	a.sys.copyToClipboard = func(text string) { copied = text }

	su := &settingsUI{a: a}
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
	seedTestSettings(a, config.Settings{
		Commands:   []config.Command{{ID: "C1", Name: "查看改动", Command: "git status", Group: &git}},
		GroupOrder: []string{git},
	})
	su := newSettingsUI(a, library.AllRoute())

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
	if got := su.route.Get(); got != library.AllRoute() {
		t.Errorf("点击 ⋯ 编辑按钮不该顺带切走当前路由: got=%+v want=all", got)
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

// 侧栏底部和列表滚到底部都要留出避开 16pt 窗口圆角的呼吸空间。
func TestLibraryWindowBottomBreathingRoom(t *testing.T) {
	t.Run("侧栏底部留白", func(t *testing.T) {
		a := newTestApp(t)
		seedTestSettings(a, config.Settings{GroupOrder: []string{"Git"}})
		su := newSettingsUI(a, library.SettingsRoute())

		const h = 560
		tt := ui.NewTester(func() { su.sidebarLib() }, libSidebarWidth, h)
		defer tt.Close()
		tt.Frame()

		r, ok := tt.Find("设置")
		if !ok {
			t.Fatal("找不到侧栏底部「设置」项")
		}
		assertBottomGap(t, tt.Image(), int(r.Center().X), int(r.Y+r.H), h, 14, "侧栏「设置」")
	})

	t.Run("中栏命令列表滚到底部留白与滚动条内缩", func(t *testing.T) {
		a := newTestApp(t)
		cmds := make([]config.Command, 20)
		for i := range cmds {
			cmds[i] = config.Command{
				ID:      fmt.Sprintf("C%d", i),
				Name:    fmt.Sprintf("item%02d", i),
				Command: "true",
			}
		}
		seedTestSettings(a, config.Settings{Commands: cmds})
		su := newSettingsUI(a, library.AllRoute())
		su.selCmd.Set("C19")

		const h = 400
		tt := ui.NewTester(func() { su.commandsRoute() }, 820, h)
		defer tt.Close()
		tt.Frame()

		for range 8 {
			tt.Wheel(ui.Point{X: 180, Y: 200}, 0, 400, true, 0)
			tt.Frame()
		}
		tt.MoveTo(ui.Point{X: 180, Y: 200})
		tt.Frame()

		r, ok := tt.Find("item19")
		if !ok {
			t.Fatalf("滚到底部后找不到最后一条命令 item19, texts=%v", tt.Texts())
		}
		x := int(r.X + r.W + 20)
		if x >= 320 {
			x = 220
		}
		img := tt.Image()
		assertBottomGap(t, img, x, int(r.Y+r.H), h, 17, "命令列表 item19")
		assertListScrollbarBottomClearance(t, img, libListWidth, h, 10, "命令列表")
	})

	t.Run("中栏历史列表滚到底部留白与滚动条内缩", func(t *testing.T) {
		a := newTestApp(t)
		su := newSettingsUI(a, library.HistoryRoute())
		recs := make([]history.Record, 20)
		for i := range recs {
			recs[i] = history.Record{
				ID:          fmt.Sprintf("H%d", i),
				CommandName: fmt.Sprintf("hist%02d", i),
				CommandText: "true",
				Success:     true,
				ExecutedAt:  "2026-12-13T05:00:00Z",
			}
		}
		su.records.Set(recs)
		su.histSel.Set("H19")

		const h = 400
		tt := ui.NewTester(func() { su.historyRoute() }, 820, h)
		defer tt.Close()
		tt.Frame()

		for range 8 {
			tt.Wheel(ui.Point{X: 180, Y: 200}, 0, 400, true, 0)
			tt.Frame()
		}
		tt.MoveTo(ui.Point{X: 180, Y: 200})
		tt.Frame()

		r, ok := tt.Find("hist19")
		if !ok {
			t.Fatalf("滚到底部后找不到最后一条记录 hist19, texts=%v", tt.Texts())
		}
		x := int(r.X + r.W + 20)
		if x >= 240 {
			x = 180
		}
		img := tt.Image()
		assertBottomGap(t, img, x, int(r.Y+r.H), h, 17, "历史列表 hist19")
		assertListScrollbarBottomClearance(t, img, libListWidth, h, 10, "历史列表")
	})
}

func assertBottomGap(t *testing.T, img *image.RGBA, x, topY, height, minGap int, label string) {
	t.Helper()
	bg := img.RGBAAt(x, height-1)
	pillBottom := -1
	for y := height - 1; y >= topY; y-- {
		if img.RGBAAt(x, y) != bg {
			pillBottom = y
			break
		}
	}
	if pillBottom < 0 {
		t.Fatalf("未检测到 %s 选中胶囊底边，底色=%v", label, bg)
	}
	if gap := (height - 1) - pillBottom; gap < minGap {
		t.Fatalf("%s 底部留白仅 %dpx（pillBottom=%d, h=%d），预期至少 %dpx", label, gap, pillBottom, height, minGap)
	}
}

func assertListScrollbarBottomClearance(t *testing.T, img *image.RGBA, listRight, height, minInset int, label string) {
	t.Helper()
	bg := img.RGBAAt(listRight-20, height-1)
	foundThumb := false
	for y := height - 60; y < height-minInset; y++ {
		for x := listRight - 12; x <= listRight-2; x++ {
			if img.RGBAAt(x, y) != bg {
				foundThumb = true
				break
			}
		}
		if foundThumb {
			break
		}
	}
	if !foundThumb {
		t.Fatalf("%s 滚到底部后未检测到垂直滚动条滑块，无法验证底部内缩", label)
	}
	for y := height - minInset; y < height; y++ {
		for x := listRight - 12; x <= listRight-2; x++ {
			if px := img.RGBAAt(x, y); px != bg {
				t.Fatalf("%s 滚动条侵入底部内缩区 (%d,%d)=%v，底色=%v，要求底端留出 %dpx", label, x, y, px, bg, minInset)
			}
		}
	}
}
