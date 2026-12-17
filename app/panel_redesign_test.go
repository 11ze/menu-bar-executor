package main

import (
	"maps"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// 定稿面板极简约束：搜索栏不显示条目计数、分组头不显示数字、选中行不显示 ↵。
func TestPanelMinimalChrome(t *testing.T) {
	a := panelTestApp(t)
	tt := ui.NewTester(a.view, panelWidth, panelHeight)
	defer tt.Close()
	tt.Frame()

	for _, forbidden := range []string{"2 条", "↵", "2"} {
		if hasText(tt, forbidden) {
			t.Errorf("面板出现了不该显示的装饰文案 %q, texts=%v", forbidden, tt.Texts())
		}
	}
	if !hasText(tt, "Git") {
		t.Errorf("分组名 Git 未渲染, texts=%v", tt.Texts())
	}
}

// 点击自动执行结果药丸：把完整输出写入剪贴板，并在行内给出「已复制」反馈，
// 不误触整行执行命令。
func TestPanelCopyAutoOutputShowsFeedbackWithoutExecuting(t *testing.T) {
	a := panelClickApp(t)
	var copied string
	origCopy := copyToClipboard
	copyToClipboard = func(text string) { copied = text }
	t.Cleanup(func() { copyToClipboard = origCopy })

	a.auto.Set(map[string]autoState{
		"C1": {Text: "已清理 1.2 GB", Full: "已清理 DerivedData 1.2 GB\n共 4812 个文件"},
	})
	tt := ui.NewTester(a.view, panelWidth, panelHeight)
	defer tt.Close()
	tt.Frame()

	r, ok := tt.Find("已清理 1.2 GB")
	if !ok {
		t.Fatalf("找不到自动执行状态文案, texts=%v", tt.Texts())
	}
	tt.ClickAt(r.Center())
	tt.Frame()

	if copied != "已清理 DerivedData 1.2 GB\n共 4812 个文件" {
		t.Fatalf("剪贴板内容 = %q，想要完整输出", copied)
	}
	if !hasText(tt, "已复制") {
		t.Fatalf("点击复制后未显示已复制反馈, texts=%v", tt.Texts())
	}
	if len(a.history.Records()) != 0 {
		t.Fatalf("点击状态药丸不应触发命令执行，历史记录=%d", len(a.history.Records()))
	}
}

// 自动执行加载态使用原生 Spinner，不再用裸字符圆点「●」。
func TestPanelLoadingStateUsesNativeSpinnerNotBullet(t *testing.T) {
	a := panelTestApp(t)
	a.auto.Set(map[string]autoState{"C1": {Loading: true}})
	tt := ui.NewTester(a.view, panelWidth, panelHeight)
	defer tt.Close()
	tt.Frame()

	if !hasText(tt, "执行中…") {
		t.Fatalf("加载态未显示执行中…, texts=%v", tt.Texts())
	}
	if hasText(tt, "●") {
		t.Fatalf("加载态不应再渲染裸圆点字符 ●, texts=%v", tt.Texts())
	}
}

// 空态使用线性图标，不再渲染裸 ASCII 字符「›_」。
func TestPanelEmptyStateUsesIconNotAsciiGlyph(t *testing.T) {
	a := panelTestApp(t)
	a.query.Set("zzzz-no-match")
	a.rebuild()
	tt := ui.NewTester(a.view, panelWidth, panelHeight)
	defer tt.Close()
	tt.Frame()

	if !hasText(tt, "没有匹配的命令") {
		t.Fatalf("未进入无匹配空态, texts=%v", tt.Texts())
	}
	for _, txt := range tt.Texts() {
		if strings.Contains(txt, "›_") {
			t.Fatalf("空态仍包含旧字符图标 ›_: %v", tt.Texts())
		}
	}
}

// 面板宽度收到 minWidth (360) 时仍能正常渲染，不崩溃且首行可见。
func TestPanelRendersAtMinWidth(t *testing.T) {
	a := panelTestApp(t)
	next := maps.Clone(a.auto.Peek())
	next["C1"] = autoState{Text: "已清理 1.2 GB", Full: "已清理 1.2 GB"}
	a.auto.Set(next)
	tt := ui.NewTester(a.view, minWidth, minHeight)
	defer tt.Close()
	tt.Frame()

	if _, ok := tt.Find("查看改动"); !ok {
		t.Fatalf("360px 窄宽下找不到首行命令, texts=%v", tt.Texts())
	}
}

// 行内自动执行结果应尽量利用命令名右侧的剩余宽度，不要被写死的小上限（如 210pt）过早截断。
func TestPanelAutoStatusUsesAvailableWidth(t *testing.T) {
	a := panelTestApp(t)
	longOut := "192.168.1.42 · en0 · active · gateway 192.168.1.1 · DNS 1.1.1.1"
	a.auto.Set(map[string]autoState{
		"C1": {Text: longOut, Full: longOut},
	})
	tt := ui.NewTester(a.view, panelWidth, panelHeight)
	defer tt.Close()
	tt.Frame()

	r, ok := tt.Find(longOut)
	if !ok {
		t.Fatalf("找不到长输出状态文本, texts=%v", tt.Texts())
	}
	if r.W < 280 {
		t.Fatalf("状态文本宽度仅 %.1fpt，未充分利用 640pt 面板的剩余空间", r.W)
	}
}

// 点击分类行不该抢走命令行的选中态，也不能触发命令执行。
func TestPanelGroupHeaderDoesNotTakeSelection(t *testing.T) {
	a := panelClickApp(t)
	tt := ui.NewTester(a.view, panelWidth, panelHeight)
	defer tt.Close()
	tt.Frame()

	before := a.sel.Peek()
	h, ok := tt.Find("Git")
	if !ok {
		t.Fatal("找不到分组头 Git")
	}
	tt.ClickAt(h.Center())
	tt.Frame()

	if got := a.sel.Peek(); got != before {
		t.Fatalf("点击分组头改变了选中项: got=%q want=%q", got, before)
	}
	if len(a.history.Records()) != 0 {
		t.Fatalf("点击分组头不应执行命令，历史=%d", len(a.history.Records()))
	}
}

// 方案 2 分类层级：命令行文字相对分类名向右缩进（约 8pt 阶梯），不靠横线和数字也能一眼区分。
func TestPanelCommandsIndentRightOfGroupHeader(t *testing.T) {
	a := panelTestApp(t)
	tt := ui.NewTester(a.view, panelWidth, panelHeight)
	defer tt.Close()
	tt.Frame()

	grp, ok := tt.Find("Git")
	if !ok {
		t.Fatal("找不到分组头 Git")
	}
	cmd, ok := tt.Find("查看改动")
	if !ok {
		t.Fatal("找不到命令行 查看改动")
	}
	if cmd.X-grp.X < 6 {
		t.Fatalf("命令行左缘 %.1f 未相对分类名 %.1f 向右缩进", cmd.X, grp.X)
	}
}

// 点自动执行状态药丸复制后，不得吞掉用户下一次点击同一命令行的执行操作，
// 且搜索框应保持焦点（按回车仍执行选中命令，而不是再次触发复制）。
func TestPanelCopyAutoOutputKeepsFocusAndAllowsNextRowClick(t *testing.T) {
	a := panelClickApp(t)
	var copied int
	origCopy := copyToClipboard
	copyToClipboard = func(string) { copied++ }
	t.Cleanup(func() { copyToClipboard = origCopy })

	a.auto.Set(map[string]autoState{
		"C1": {Text: "已清理 1.2 GB", Full: "已清理 1.2 GB"},
	})
	tt := ui.NewTester(a.view, panelWidth, panelHeight)
	defer tt.Close()
	tt.Frame()

	if err := tt.Focus("搜索命令"); err != nil {
		t.Fatal(err)
	}
	pill, ok := tt.Find("已清理 1.2 GB")
	if !ok {
		t.Fatal("找不到状态药丸")
	}
	tt.ClickAt(pill.Center())
	tt.Frame()

	if copied != 1 {
		t.Fatalf("点击药丸复制次数 = %d，想要 1", copied)
	}
	if !tt.Focused("搜索命令") {
		t.Fatal("点击状态药丸后搜索框失去焦点，回车会被按钮劫持")
	}

	// 紧接着点击同一行的命令名，第一次点击就必须立刻执行，不能被残留状态吞掉。
	rowText, ok := tt.Find("查看改动")
	if !ok {
		t.Fatal("找不到命令行 查看改动")
	}
	tt.ClickAt(rowText.Center())
	if !waitRan(a) {
		t.Fatal("复制后再点同一命令行被静默吞掉，未执行")
	}
	if got := a.history.Records()[0].CommandName; got != "查看改动" {
		t.Fatalf("执行了别的命令：%s", got)
	}
}

// 点击分类行不抢走搜索框焦点；列表获焦后用方向键跨分组移动不能卡死在分组头。
func TestPanelGroupHeaderFocusAndCrossGroupArrowNavigation(t *testing.T) {
	a := panelScrollApp(t, 2) // Git(item00, item01) + Work(zebra)
	tt := ui.NewTester(a.view, panelWidth, panelHeight)
	defer tt.Close()
	tt.Frame()

	if err := tt.Focus("搜索命令"); err != nil {
		t.Fatal(err)
	}
	h, ok := tt.Find("Git")
	if !ok {
		t.Fatal("找不到分组头 Git")
	}
	tt.ClickAt(h.Center())
	tt.Frame()
	if !tt.Focused("搜索命令") {
		t.Fatal("点击分组头抢走了搜索框焦点")
	}

	// 模拟 Tab 将焦点移到列表后，连按两次 ↓ 必须越过 Work 分组头选到 zebra。
	a.list.Focus()
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Frame()

	selCmd := a.model.Peek().SelectedCommand()
	if selCmd == nil || selCmd.Name != "zebra" {
		t.Fatalf("列表获焦按 ↓ 跨组失败：selected=%+v sel=%q", selCmd, a.sel.Peek())
	}

	// 再按 ↑ 必须越过 Work 分组头回到 item01。
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	selCmd = a.model.Peek().SelectedCommand()
	if selCmd == nil || selCmd.Name != "item01" {
		t.Fatalf("列表获焦按 ↑ 跨组失败：selected=%+v sel=%q", selCmd, a.sel.Peek())
	}
}

// ⌘1–⌘9 角标只在按住 ⌘ 时动态出现（通过 ui.Show 读取 Modifiers），松开后收起，且第 10 项起不显示。
func TestPanelCmdBadgesShowOnlyWhileHoldingCmd(t *testing.T) {
	a := panelScrollApp(t, 12)
	tt := ui.NewTester(a.view, panelWidth, panelHeight)
	defer tt.Close()
	tt.Frame()

	if hasText(tt, "⌘1") {
		t.Fatalf("未按 ⌘ 时不应显示 ⌘1 角标, texts=%v", tt.Texts())
	}

	tt.HoldModifiers(ui.Cmd)
	tt.Frame()
	if !hasText(tt, "⌘1") || !hasText(tt, "⌘2") {
		t.Fatalf("按住 ⌘ 时应动态显示 ⌘1/⌘2 角标, texts=%v", tt.Texts())
	}
	if hasText(tt, "⌘10") {
		t.Fatalf("第 10 项不应显示 ⌘10 角标, texts=%v", tt.Texts())
	}

	tt.HoldModifiers(0)
	tt.Frame()
	if hasText(tt, "⌘1") {
		t.Fatalf("松开 ⌘ 后应隐藏 ⌘1 角标, texts=%v", tt.Texts())
	}
}
