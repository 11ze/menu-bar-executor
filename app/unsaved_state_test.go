package main

import (
	"os"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"menubar-executor/internal/config"
)

// 命令在磁盘和内存里都靠 ID 认：用 UUID 形式，读回 settings.json 时才不会被重新分配。
const (
	idA = "11111111-1111-4111-8111-111111111111"
	idB = "22222222-2222-4222-8222-222222222222"
	idN = "33333333-3333-4333-8333-333333333333"
)

func diskCmd(id, name string) config.Command {
	return config.Command{ID: id, Name: name, Command: "echo " + name, Notification: true}
}

// savedLibraryUI 造一份「磁盘上已有这些命令」的命令库界面，建好比对基准。
func savedLibraryUI(t *testing.T, cmds ...config.Command) (*app, *settingsUI) {
	t.Helper()
	a := newTestApp(t)
	a.settings = config.Settings{Commands: cmds}
	su := newLibraryUI(a)
	su.markSaved()
	return a, su
}

func loadSettings(t *testing.T, a *app) config.Settings {
	t.Helper()
	st, err := config.LoadSettings(a.settingsPath)
	if err != nil {
		t.Fatalf("读回 settings.json: %v", err)
	}
	return st
}

func loadCommands(t *testing.T, a *app) []config.Command {
	t.Helper()
	return loadSettings(t, a).Commands
}

// settingsFileExists 报告磁盘上有没有 settings.json：读配置时文件不存在不算错，
// 所以要断「不该写盘」只能看文件在不在。
func settingsFileExists(t *testing.T, a *app) bool {
	t.Helper()
	_, err := os.Stat(a.settingsPath)
	if err != nil && !os.IsNotExist(err) {
		t.Fatalf("看 settings.json: %v", err)
	}
	return err == nil
}

// 圆点只亮在改过的那条上：按 id 对齐，别条干净的命令不受牵连。
func TestCardDirtyIsPerCommand(t *testing.T) {
	_, su := savedLibraryUI(t, diskCmd(idA, "第一条"), diskCmd(idB, "第二条"))
	dirty := ui.NewMemo(su.dirty)
	if dirty.Get() || su.dirtyCount() != 0 {
		t.Fatal("刚打开不该有未保存")
	}

	su.cards[0].name.Set("第一条改")
	su.refreshDirty()

	if !su.cardDirty(su.cards[0]) {
		t.Error("改过的那条应算未保存")
	}
	if su.cardDirty(su.cards[1]) {
		t.Error("没动过的另一条不该亮圆点")
	}
	if su.dirtyCount() != 1 || !dirty.Get() {
		t.Errorf("未保存条数 = %d, dirty=%v，想要 1 条", su.dirtyCount(), dirty.Get())
	}
}

// 新增的行只标「新增」：磁盘上没有它本来就算未保存，但旧行不能因此一起变脏。
func TestNewCommandRowIsNewAndLeavesSavedRowsClean(t *testing.T) {
	_, su := savedLibraryUI(t, diskCmd(idA, "第一条"))

	su.appendNewCommand(newCmd(idN))
	rebuildCards(su)
	su.refreshDirty()

	added := su.cards[indexOfCommand(su.cards, idN)]
	if added == nil || !su.cardIsNew(added) {
		t.Fatal("新增行应标成新增")
	}
	if su.cardIsNew(su.cards[0]) {
		t.Error("磁盘上已有的行不是新增")
	}
	if su.cardDirty(su.cards[0]) {
		t.Error("新增一条不该把旧行也标成改过")
	}
	if su.dirtyCount() != 1 {
		t.Errorf("未保存条数 = %d，想要 1（只算新增那条）", su.dirtyCount())
	}
}

// 保存只写当前这条：另有一条改过但没有点保存，它的改动不能跟着落盘。
func TestSaveCardWritesOnlyThatCommand(t *testing.T) {
	a, su := savedLibraryUI(t, diskCmd(idA, "第一条"), diskCmd(idB, "第二条"))
	su.cards[0].name.Set("第一条改")
	su.cards[1].name.Set("第二条改")
	su.refreshDirty()

	if !su.saveCard(idA) {
		t.Fatal("保存当前条失败")
	}

	saved := loadCommands(t, a)
	if len(saved) != 2 || saved[0].Name != "第一条改" || saved[1].Name != "第二条" {
		t.Fatalf("磁盘 = %+v，想要第一条落盘、第二条保持原样", saved)
	}
	if su.cardDirty(su.cards[0]) {
		t.Error("保存后这条不该再算未保存")
	}
	if !su.cardDirty(su.cards[1]) {
		t.Error("没保存的那条改动应该还在")
	}
	if su.dirtyCount() != 1 {
		t.Errorf("未保存条数 = %d，想要 1", su.dirtyCount())
	}
}

// 保存一条之后别条没保存的改动得留在内存副本里：build() 重建卡片是照它长的。
func TestSaveCardKeepsOtherCardsEditsAcrossRebuild(t *testing.T) {
	_, su := savedLibraryUI(t, diskCmd(idA, "第一条"), diskCmd(idB, "第二条"))
	su.cards[0].name.Set("第一条改")
	su.cards[1].name.Set("第二条改")
	su.refreshDirty()

	if !su.saveCard(idA) {
		t.Fatal("保存当前条失败")
	}
	rebuildCards(su)
	su.refreshDirty()

	if got := su.cards[1].name.Peek(); got != "第二条改" {
		t.Errorf("重建后另一条的名字 = %q，想要 第二条改", got)
	}
	if !su.cardDirty(su.cards[1]) || su.dirtyCount() != 1 {
		t.Errorf("重建后另一条应仍算未保存：dirty=%v count=%d", su.cardDirty(su.cards[1]), su.dirtyCount())
	}
}

// 即时落盘（换组、分组显隐）只带本次结构改动：保存过一条之后，别条卡片上还没点保存的
// 字段编辑不能趁机写进磁盘，圆点和侧栏数字也得留着。
func TestImmediatePersistSkipsOtherCardsUnsavedEdits(t *testing.T) {
	a, su := savedLibraryUI(t, diskCmd(idA, "第一条"), diskCmd(idB, "第二条"))
	su.cards[0].name.Set("第一条改")
	su.cards[1].name.Set("第二条改")
	su.refreshDirty()
	if !su.saveCard(idA) {
		t.Fatal("保存当前条失败")
	}

	su.moveCommandToGroup(idB, "运维")
	su.setGroupVisible("运维", false)

	saved := loadSettings(t, a)
	if len(saved.Commands) != 2 {
		t.Fatalf("磁盘命令数 = %d，想要 2", len(saved.Commands))
	}
	if saved.Commands[0].Name != "第一条改" {
		t.Errorf("第一条的名字 = %q，想要 第一条改（已保存）", saved.Commands[0].Name)
	}
	if saved.Commands[1].Name != "第二条" {
		t.Errorf("第二条的名字 = %q，想要 第二条：没点保存的编辑不该被即时落盘带进磁盘", saved.Commands[1].Name)
	}
	if saved.Commands[1].Group == nil || *saved.Commands[1].Group != "运维" {
		t.Errorf("第二条的分组 = %v，想要 运维（换组即时生效）", saved.Commands[1].Group)
	}
	if !slices.Contains(saved.HiddenGroups, "运维") {
		t.Errorf("隐藏分组 = %v，想要含 运维", saved.HiddenGroups)
	}
	if su.cardDirty(su.cards[0]) {
		t.Error("第一条已保存，不该再算未保存")
	}
	if !su.cardDirty(su.cards[1]) || su.dirtyCount() != 1 {
		t.Errorf("第二条仍应算未保存：dirty=%v count=%d", su.cardDirty(su.cards[1]), su.dirtyCount())
	}
}

// 新增行保存时按卡片当前顺序插进磁盘快照，不用整表重写。
func TestSaveCardInsertsNewCommandInOrder(t *testing.T) {
	a, su := savedLibraryUI(t, diskCmd(idA, "第一条"))
	su.appendNewCommand(newCmd(idN))
	rebuildCards(su)
	su.cards[1].name.Set("新命令改名")
	su.refreshDirty()

	if !su.saveCard(idN) {
		t.Fatal("保存新增行失败")
	}

	saved := loadCommands(t, a)
	if got := commandIDs(saved); !slices.Equal(got, []string{idA, idN}) {
		t.Fatalf("磁盘命令 = %v，想要 [%s %s]", got, idA, idN)
	}
	if saved[1].Name != "新命令改名" {
		t.Errorf("新增行的名字 = %q，想要 新命令改名", saved[1].Name)
	}
	if su.cardIsNew(su.cards[1]) || su.cardDirty(su.cards[1]) {
		t.Error("保存后不该再标新增或未保存")
	}
	if su.dirtyCount() != 0 {
		t.Errorf("保存后未保存条数 = %d，想要 0", su.dirtyCount())
	}
}

// 干净的那条没有可保存的内容：不当成写盘成功，也不碰磁盘。
func TestSaveCardIgnoresCleanCommand(t *testing.T) {
	a, su := savedLibraryUI(t, diskCmd(idA, "第一条"))
	if su.saveCard(idA) {
		t.Error("没改动却报保存成功")
	}
	if su.saveCard("不存在的命令") {
		t.Error("找不到的命令不该报保存成功")
	}
	if settingsFileExists(t, a) {
		t.Error("没有改动不该写盘")
	}
}

// 撤销只回退当前这条，别的命令的未保存改动原样留着。
func TestUndoCardRestoresOnlyThatCommand(t *testing.T) {
	a, su := savedLibraryUI(t, diskCmd(idA, "第一条"), diskCmd(idB, "第二条"))
	su.cards[0].name.Set("第一条改")
	su.cards[1].name.Set("第二条改")
	su.refreshDirty()

	if !su.undoCard(idA) {
		t.Fatal("撤销当前条失败")
	}

	if got := su.cards[0].name.Peek(); got != "第一条" {
		t.Errorf("撤销后的名字 = %q，想要 第一条", got)
	}
	if su.cardDirty(su.cards[0]) {
		t.Error("撤销后这条不该再算未保存")
	}
	if got := su.cards[1].name.Peek(); got != "第二条改" || !su.cardDirty(su.cards[1]) {
		t.Error("撤销不该动别的命令")
	}
	if su.dirtyCount() != 1 {
		t.Errorf("未保存条数 = %d，想要 1", su.dirtyCount())
	}
	if got := su.a.settings.Commands[0].Name; got != "第一条" {
		t.Errorf("内存副本没跟上撤销：%q", got)
	}
	if settingsFileExists(t, a) {
		t.Error("撤销不该写盘")
	}
}

// 新增行磁盘上还没有，撤销就是把它从列表里拿掉，选中挪到相邻那条。
func TestUndoNewCommandRemovesRow(t *testing.T) {
	a, su := savedLibraryUI(t, diskCmd(idA, "第一条"))
	su.appendNewCommand(newCmd(idN))
	rebuildCards(su)
	su.selCmd.Set(idN)
	su.refreshDirty()

	if !su.undoCard(idN) {
		t.Fatal("撤销新增行失败")
	}

	if got := cardIDs(su.cards); !slices.Equal(got, []string{idA}) {
		t.Fatalf("卡片 = %v，想要只剩 [%s]", got, idA)
	}
	if got := cardIDs(su.cardsSig.Peek()); !slices.Equal(got, []string{idA}) {
		t.Fatalf("卡片信号 = %v，想要只剩 [%s]", got, idA)
	}
	if got := su.selCmd.Peek(); got != idA {
		t.Errorf("选中 = %q，想要相邻的 %s", got, idA)
	}
	if su.dirtyCount() != 0 {
		t.Errorf("撤销新增后未保存条数 = %d，想要 0", su.dirtyCount())
	}
	if got := commandIDs(su.a.settings.Commands); !slices.Equal(got, []string{idA}) {
		t.Errorf("内存副本 = %v，想要只剩 [%s]", got, idA)
	}
	if settingsFileExists(t, a) {
		t.Error("撤销新增不该写盘")
	}
}

// 删除确认后立即落盘：写的是磁盘快照去掉这条，别的卡片未保存的编辑不进文件。
func TestDeleteSavedCommandPersistsOnlyTheDeletion(t *testing.T) {
	a, su := savedLibraryUI(t, diskCmd(idA, "第一条"), diskCmd(idB, "第二条"))
	su.cards[0].name.Set("第一条改")
	su.refreshDirty()

	if !su.deleteCommandAt(indexOfCommand(su.cards, idB)) {
		t.Fatal("删除失败")
	}
	rebuildCards(su)
	su.refreshDirty()

	saved := loadCommands(t, a)
	if got := commandIDs(saved); !slices.Equal(got, []string{idA}) {
		t.Fatalf("磁盘命令 = %v，想要只剩 [%s]", got, idA)
	}
	if saved[0].Name != "第一条" {
		t.Errorf("删除把别的未保存编辑写盘了：%q", saved[0].Name)
	}
	if got := su.cards[0].name.Peek(); got != "第一条改" {
		t.Errorf("内存里保留的编辑 = %q，想要 第一条改", got)
	}
	if !su.cardDirty(su.cards[0]) || su.dirtyCount() != 1 {
		t.Errorf("别的命令还有未保存改动时未保存条数 = %d，想要 1", su.dirtyCount())
	}
}

// 还没保存的新增行删掉就彻底没了：磁盘原样不动，也不留未保存状态。
func TestDeleteNewCommandLeavesDiskUntouched(t *testing.T) {
	a, su := savedLibraryUI(t, diskCmd(idA, "第一条"))
	su.appendNewCommand(newCmd(idN))
	rebuildCards(su)
	su.refreshDirty()

	if !su.deleteCommandAt(indexOfCommand(su.cards, idN)) {
		t.Fatal("删除新增行失败")
	}
	rebuildCards(su)
	su.refreshDirty()

	if su.dirtyCount() != 0 {
		t.Errorf("删掉新增行后未保存条数 = %d，想要 0", su.dirtyCount())
	}
	if got := commandIDs(loadCommands(t, a)); !slices.Equal(got, []string{idA}) {
		t.Errorf("磁盘命令 = %v，想要只剩 [%s]", got, idA)
	}
}

// ⌘S 保存当前选中的那条，不顺手替别条落盘。
func TestSaveSelectedCardSavesOnlySelection(t *testing.T) {
	a, su := savedLibraryUI(t, diskCmd(idA, "第一条"), diskCmd(idB, "第二条"))
	su.cards[0].name.Set("第一条改")
	su.cards[1].name.Set("第二条改")
	su.selCmd.Set(idA)
	su.refreshDirty()

	if !su.saveSelectedCard() {
		t.Fatal("保存选中命令失败")
	}
	saved := loadCommands(t, a)
	if saved[0].Name != "第一条改" || saved[1].Name != "第二条" {
		t.Fatalf("磁盘 = %+v，只该落盘选中的那条", saved)
	}
	if su.dirtyCount() != 1 {
		t.Errorf("未保存条数 = %d，想要 1", su.dirtyCount())
	}

	su.selCmd.Set("")
	if su.saveSelectedCard() {
		t.Error("没有选中命令时不该报保存成功")
	}
}

// 关窗确认要说清有几条命令没保存：数的是全局未保存条数，不只是当前这条。
func TestCloseConfirmMessageCountsUnsavedCommands(t *testing.T) {
	_, su := savedLibraryUI(t, diskCmd(idA, "第一条"), diskCmd(idB, "第二条"), diskCmd(idN, "第三条"))
	su.cards[0].name.Set("第一条改")
	su.cards[1].name.Set("第二条改")
	su.refreshDirty()

	want := "有 2 条命令的修改未保存，仍要关闭吗？"
	if got := su.closeConfirmMessage(); got != want {
		t.Errorf("关窗确认 = %q，想要 %q", got, want)
	}
}

// 当前条干净时「保存更改」「撤销」都点不动：没有可保存或可撤销的内容。
func TestInspectorActionsDisabledWhenClean(t *testing.T) {
	_, su := savedLibraryUI(t, diskCmd(idA, "第一条"))
	c := su.cards[0]
	tt := ui.NewTester(func() { su.inspectorFor(c) }, 512, 620)
	defer tt.Close()
	tt.Frame()

	// 置灰的按钮不接点击：点它可能直接报找不到可点的元素，两种都算挡住。
	_ = tt.Click("保存更改")
	_ = tt.Click("撤销")
	tt.Frame()
	if msg, ok := savedToast(tt); ok {
		t.Errorf("干净的卡片不该能保存: %q", msg)
	}
	if tt.HasExactText("已撤销") {
		t.Error("干净的卡片不该能撤销")
	}
	if su.cardDirty(c) {
		t.Fatal("前提：这条是干净的")
	}
}

// 列表行：改过的行尾有圆点（读屏读作未保存），新增行是「新增」标签，两者不并存。
func TestListRowMarksEditedAndNewCommands(t *testing.T) {
	a, su := savedLibraryUI(t, diskCmd(idA, "第一条"))
	su.appendNewCommand(newCmd(idN))
	rebuildCards(su)
	su.cards[0].name.Set("第一条改")
	su.refreshDirty()

	tt := ui.NewTester(func() { su.commandsRoute() }, 820, 560)
	defer tt.Close()
	tt.Frame()

	if _, ok := tt.Find("未保存"); !ok {
		t.Errorf("改过的行应有圆点, texts=%v", tt.Texts())
	}
	if !tt.HasExactText("新增") {
		t.Errorf("新增行应有「新增」标签, texts=%v", tt.Texts())
	}
	if settingsFileExists(t, a) {
		t.Fatal("前提：这一步还没写盘")
	}

	if !su.saveCard(idA) {
		t.Fatal("保存当前条失败")
	}
	tt.Frame()
	if _, ok := tt.Find("未保存"); ok {
		t.Error("保存后圆点应消失")
	}
	if !tt.HasExactText("新增") {
		t.Error("还没保存的新增行应继续标「新增」")
	}
}

// 侧栏「全部命令」右侧显示全局未保存条数，0 条时不显示。
func TestSidebarShowsUnsavedCount(t *testing.T) {
	_, su := savedLibraryUI(t, diskCmd(idA, "第一条"), diskCmd(idB, "第二条"))
	tt := ui.NewTester(func() { su.sidebarLib() }, 240, 400)
	defer tt.Close()
	tt.Frame()

	if tt.HasExactText("2") {
		t.Fatal("没有未保存时不该显示数字")
	}
	su.cards[0].name.Set("第一条改")
	su.cards[1].name.Set("第二条改")
	su.refreshDirty()
	tt.Frame()
	if !tt.HasExactText("2") {
		t.Errorf("侧栏应显示未保存条数 2, texts=%v", tt.Texts())
	}

	if !su.saveCard(idA) {
		t.Fatal("保存当前条失败")
	}
	tt.Frame()
	if !tt.HasExactText("1") {
		t.Errorf("存掉一条后侧栏应显示 1, texts=%v", tt.Texts())
	}
}

// 设置页拨开关只写偏好项：单条保存之后，别条卡片还没保存的编辑不能跟着落盘。
func TestPrefsChangeSkipsOtherCardsUnsavedEdits(t *testing.T) {
	a, su := savedLibraryUI(t, diskCmd(idA, "第一条"), diskCmd(idB, "第二条"))
	stubLoginItem(t, false, nil)
	su.launchAtLogin = ui.NewSignal(false)
	su.inputSource = ui.NewSignal("不切换")
	su.inputIDs = map[string]string{"不切换": ""}
	su.cards[0].name.Set("第一条改")
	su.cards[1].name.Set("第二条改")
	su.refreshDirty()
	if !su.saveCard(idA) {
		t.Fatal("保存当前条失败")
	}

	su.launchAtLogin.Set(true)
	su.prefsChanged()

	saved := loadSettings(t, a)
	if len(saved.Commands) != 2 || saved.Commands[0].Name != "第一条改" || saved.Commands[1].Name != "第二条" {
		t.Fatalf("磁盘命令 = %+v，想要只有第一条的改动落盘", saved.Commands)
	}
	if !saved.LaunchAtLogin {
		t.Error("偏好项没落盘")
	}
	if !su.cardDirty(su.cards[1]) || su.dirtyCount() != 1 {
		t.Errorf("第二条仍应算未保存：dirty=%v count=%d", su.cardDirty(su.cards[1]), su.dirtyCount())
	}
}

// 即时落盘只带结构改动：检查器里没保存的分组编辑，不能因为保存过别条后动一下分组就落盘。
func TestImmediatePersistSkipsUnsavedGroupEdit(t *testing.T) {
	a, su := savedLibraryUI(t, diskCmd(idA, "第一条"), diskCmd(idB, "第二条"))
	su.cards[0].name.Set("第一条改")
	su.cards[1].group.Set("运维")
	su.refreshDirty()
	if !su.saveCard(idA) {
		t.Fatal("保存当前条失败")
	}

	su.setGroupVisible("运维", false)

	saved := loadCommands(t, a)
	if saved[1].Group != nil {
		t.Fatalf("第二条的分组 = %v，想要未分组：没保存的分组编辑不该被即时落盘带进磁盘", *saved[1].Group)
	}
	if !su.cardDirty(su.cards[1]) || su.dirtyCount() != 1 {
		t.Errorf("第二条仍应算未保存：dirty=%v count=%d", su.cardDirty(su.cards[1]), su.dirtyCount())
	}
}
