package main

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"menubar-executor/internal/config"
)

// rebuildCards 模拟 build() 的卡片回填（不建窗口）：新增、删除后卡片就是从 settings 重造的。
func rebuildCards(su *settingsUI) {
	cards := make([]*commandCard, 0, len(su.a.settings.Commands))
	for i := range su.a.settings.Commands {
		cards = append(cards, newCard(&su.a.settings.Commands[i]))
	}
	su.cards = cards
	su.cardsSig.Set(cards)
}

func newCmd(id string) config.Command {
	return config.Command{ID: id, Name: "新命令", Command: "echo hi", Notification: true}
}

// 新增命令落在第一栏当前选中的分组里，排到列表末尾（不置顶）。
func TestAddCommandJoinsCurrentRouteGroup(t *testing.T) {
	dev := "开发"
	a := newTestApp(t)
	a.settings = config.Settings{
		Commands:   []config.Command{{ID: "C1", Name: "旧命令", Command: "echo old", Group: &dev, Notification: true}},
		GroupOrder: []string{"开发"},
	}
	su := newLibraryUI(a)
	su.markSaved()
	su.route.Set("group:开发")

	added := su.appendNewCommand(newCmd("N1"))
	if added.Group == nil || *added.Group != "开发" {
		t.Fatalf("新命令分组 = %v，想要 开发", added.Group)
	}
	cmds := a.settings.Commands
	if len(cmds) != 2 || cmds[1].ID != "N1" || cmds[1].Group == nil || *cmds[1].Group != "开发" {
		t.Fatalf("新命令应加在末尾并归到当前分组: %+v", cmds)
	}
}

// 路由不在分组里（全部命令、未分组、历史、设置）时不归组，和原来一样。
func TestAddCommandOutsideGroupStaysUngrouped(t *testing.T) {
	for _, route := range []string{"all", "ungrouped", "history", "settings"} {
		a := newTestApp(t)
		su := newLibraryUI(a)
		su.markSaved()
		su.route.Set(route)

		added := su.appendNewCommand(newCmd("N1"))
		if added.Group != nil {
			t.Errorf("路由 %q 下不该归组，got %q", route, *added.Group)
		}
		if cmds := a.settings.Commands; len(cmds) != 1 || cmds[0].ID != "N1" {
			t.Errorf("路由 %q 下新命令没进列表: %+v", route, cmds)
		}
	}
}

// 新增后不保存直接删掉，内存回到磁盘原样，不该再提示未保存。
func TestAddThenDeleteIsNotDirty(t *testing.T) {
	dev := "开发"
	a := newTestApp(t)
	a.settings = config.Settings{
		Commands:   []config.Command{{ID: "C1", Name: "旧命令", Command: "echo old", Group: &dev, Notification: true}},
		GroupOrder: []string{"开发"},
	}
	su := newLibraryUI(a)
	su.markSaved()
	su.route.Set("group:开发")
	dirty := ui.NewMemo(su.dirty)

	su.appendNewCommand(newCmd("N1"))
	rebuildCards(su)
	su.refreshDirty()
	if !dirty.Get() {
		t.Fatal("新增后应算未保存")
	}

	if !su.deleteCommandAt(indexOfCommand(su.cards, "N1")) {
		t.Fatal("删除新命令失败")
	}
	rebuildCards(su)
	su.refreshDirty()
	if dirty.Get() {
		t.Fatal("新增又删掉后不该再提示未保存")
	}
}

// 改了刚新增的那条再删掉，同样回到原样，不算未保存。
func TestEditThenDeleteAddedCommandIsNotDirty(t *testing.T) {
	a := newTestApp(t)
	su := newLibraryUI(a)
	su.markSaved()
	dirty := ui.NewMemo(su.dirty)

	su.appendNewCommand(newCmd("N1"))
	rebuildCards(su)
	su.cards[0].name.Set("改过的名字")
	su.refreshDirty()
	if !dirty.Get() {
		t.Fatal("新增并改名后应算未保存")
	}

	if !su.deleteCommandAt(indexOfCommand(su.cards, "N1")) {
		t.Fatal("删除新命令失败")
	}
	rebuildCards(su)
	su.refreshDirty()
	if dirty.Get() {
		t.Fatal("新增的那条删掉后不该再提示未保存")
	}
}

// 删掉的是磁盘上已有的命令：这是真的改动，删前改过它也一样要提示未保存。
func TestDeleteSavedCommandIsDirty(t *testing.T) {
	a := newTestApp(t)
	a.settings = config.Settings{Commands: []config.Command{
		{ID: "C1", Name: "第一条", Command: "echo 1", Notification: true},
		{ID: "C2", Name: "第二条", Command: "echo 2", Notification: true},
	}}
	su := newLibraryUI(a)
	su.markSaved()
	dirty := ui.NewMemo(su.dirty)

	su.cards[0].name.Set("随手改一下")
	if !su.deleteCommandAt(indexOfCommand(su.cards, "C1")) {
		t.Fatal("删除失败")
	}
	rebuildCards(su)
	su.refreshDirty()
	if !dirty.Get() {
		t.Fatal("删掉已保存的命令应算未保存")
	}
}

// 改了 A 的字段又删掉 B：A 的改动还在，仍要提示未保存。
func TestEditOneDeleteAnotherIsDirty(t *testing.T) {
	a := newTestApp(t)
	a.settings = config.Settings{Commands: []config.Command{
		{ID: "C1", Name: "第一条", Command: "echo 1", Notification: true},
		{ID: "C2", Name: "第二条", Command: "echo 2", Notification: true},
	}}
	su := newLibraryUI(a)
	su.markSaved()
	dirty := ui.NewMemo(su.dirty)

	su.cards[0].name.Set("随手改一下")
	if !su.deleteCommandAt(indexOfCommand(su.cards, "C2")) {
		t.Fatal("删除失败")
	}
	rebuildCards(su)
	su.refreshDirty()
	if !dirty.Get() {
		t.Fatal("别的命令还有未保存改动时应继续提示")
	}
}

// 新增提示要说清落在哪个分组。
func TestAddedNoticeNamesGroup(t *testing.T) {
	dev := "开发"
	if got := addedNotice(&dev); got != "已新增到「开发」，点「保存更改」后生效" {
		t.Errorf("分组提示 = %q", got)
	}
	if got := addedNotice(nil); got != "已新增到未分组，点「保存更改」后生效" {
		t.Errorf("未分组提示 = %q", got)
	}
}

// 新增后清空第二栏搜索框，否则新命令可能被搜索词滤掉，点了像没反应。
func TestAddCommandClearsListSearch(t *testing.T) {
	body := stripCommentLines(funcBody(t, "settings_window.go", "func (su *settingsUI) addCommand() {"))
	if !strings.Contains(body, "su.listQ.Set(\"\")") {
		t.Error("addCommand 没清空搜索框")
	}
}

// 当前分组被隐藏时新增：仍归到该分组，隐藏状态原样不动。
func TestAddCommandKeepsGroupHidden(t *testing.T) {
	dev := "开发"
	a := newTestApp(t)
	a.settings = config.Settings{
		Commands:     []config.Command{{ID: "C1", Name: "旧命令", Command: "echo old", Group: &dev, Notification: true}},
		GroupOrder:   []string{"开发"},
		HiddenGroups: []string{"开发"},
	}
	su := newLibraryUI(a)
	su.markSaved()
	su.route.Set("group:开发")

	added := su.appendNewCommand(newCmd("N1"))
	if added.Group == nil || *added.Group != "开发" {
		t.Fatalf("新命令分组 = %v，想要 开发", added.Group)
	}
	if got := a.settings.HiddenGroups; len(got) != 1 || got[0] != "开发" {
		t.Fatalf("新增不该改隐藏分组: %v", got)
	}
}

// 落盘后「未保存」提示要消失，磁盘内容跟界面一致。
// ID 用 UUID 形式：读盘时非 UUID 的 id 会被重新分配，看不出保存了什么。
func TestSaveCurrentClearsDirty(t *testing.T) {
	const c1, n1 = "11111111-1111-4111-8111-111111111111", "22222222-2222-4222-8222-222222222222"
	a := newTestApp(t)
	a.settings = config.Settings{Commands: []config.Command{
		{ID: c1, Name: "第一条", Command: "echo 1", Notification: true},
	}}
	su := newLibraryUI(a)
	su.markSaved()
	dirty := ui.NewMemo(su.dirty)

	su.appendNewCommand(newCmd(n1))
	rebuildCards(su)
	su.refreshDirty()
	if !dirty.Get() {
		t.Fatal("新增后应算未保存")
	}

	su.saveCurrent()
	if dirty.Get() {
		t.Fatal("落盘后不该再提示未保存")
	}
	st, err := config.LoadSettings(a.settingsPath)
	if err != nil {
		t.Fatalf("读回磁盘设置失败: %v", err)
	}
	if got := commandIDs(st.Commands); len(got) != 2 || got[1] != n1 {
		t.Fatalf("磁盘里的命令 = %v，想要 [%s %s]", got, c1, n1)
	}
}
