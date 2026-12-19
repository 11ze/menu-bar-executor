package main

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"menubar-executor/internal/config"
	"menubar-executor/internal/library"
)

func newCmd(id string) config.Command {
	return config.Command{ID: id, Name: "新命令", Command: "echo hi", Notification: true}
}

func TestAddCommandJoinsCurrentRouteGroup(t *testing.T) {
	dev := "开发"
	a := newTestApp(t)
	seedTestSettings(a, config.Settings{
		Commands:   []config.Command{{ID: "C1", Name: "旧命令", Command: "echo old", Group: &dev, Notification: true}},
		GroupOrder: []string{"开发"},
	})
	su := newLibraryUI(a)
	su.route.Set(library.GroupRoute("开发"))

	added := su.appendNewCommand(newCmd("N1"))
	if added.Group == nil || *added.Group != "开发" {
		t.Fatalf("新命令分组 = %v，想要 开发", added.Group)
	}
	cmds := su.state.Drafts()
	if len(cmds) != 2 || cmds[1].ID != "N1" || cmds[1].Group == nil || *cmds[1].Group != "开发" {
		t.Fatalf("新命令应加在末尾并归到当前分组: %+v", cmds)
	}
	if len(a.store.Current().Commands) != 1 {
		t.Fatalf("未保存的新命令不该泄露进已提交配置: %+v", a.store.Current().Commands)
	}
}

func TestAddCommandOutsideGroupStaysUngrouped(t *testing.T) {
	for _, route := range []library.Route{library.AllRoute(), library.UngroupedRoute(), library.HistoryRoute(), library.SettingsRoute()} {
		a := newTestApp(t)
		su := newLibraryUI(a)
		su.route.Set(route)

		added := su.appendNewCommand(newCmd("N1"))
		if added.Group != nil {
			t.Errorf("路由 %+v 下不该归组，got %q", route, *added.Group)
		}
		if cmds := su.state.Drafts(); len(cmds) != 1 || cmds[0].ID != "N1" {
			t.Errorf("路由 %+v 下新命令没进列表: %+v", route, cmds)
		}
	}
}

func TestAddThenDeleteIsNotDirty(t *testing.T) {
	dev := "开发"
	a := newTestApp(t)
	seedTestSettings(a, config.Settings{
		Commands:   []config.Command{{ID: "C1", Name: "旧命令", Command: "echo old", Group: &dev, Notification: true}},
		GroupOrder: []string{"开发"},
	})
	su := newLibraryUI(a)
	su.route.Set(library.GroupRoute("开发"))
	dirty := ui.NewMemo(su.dirty)

	su.appendNewCommand(newCmd("N1"))
	if !dirty.Get() {
		t.Fatal("新增后应算未保存")
	}
	if !su.deleteCommandAt(indexOfCommand(su.cards, "N1")) {
		t.Fatal("删除新命令失败")
	}
	if dirty.Get() {
		t.Fatal("新增又删掉后不该再提示未保存")
	}
}

func TestEditThenDeleteAddedCommandIsNotDirty(t *testing.T) {
	a := newTestApp(t)
	su := newLibraryUI(a)
	dirty := ui.NewMemo(su.dirty)

	su.appendNewCommand(newCmd("N1"))
	su.cards[0].name.Set("改过的名字")
	su.refreshDirty()
	if !dirty.Get() {
		t.Fatal("新增并改名后应算未保存")
	}
	if !su.deleteCommandAt(indexOfCommand(su.cards, "N1")) {
		t.Fatal("删除新命令失败")
	}
	if dirty.Get() {
		t.Fatal("新增的那条删掉后不该再提示未保存")
	}
}

func TestEditOneDeleteAnotherIsDirty(t *testing.T) {
	a := newTestApp(t)
	seedTestSettings(a, config.Settings{Commands: []config.Command{
		{ID: "C1", Name: "第一条", Command: "echo 1", Notification: true},
		{ID: "C2", Name: "第二条", Command: "echo 2", Notification: true},
	}})
	su := newLibraryUI(a)
	dirty := ui.NewMemo(su.dirty)

	su.cards[0].name.Set("随手改一下")
	if !su.deleteCommandAt(indexOfCommand(su.cards, "C2")) {
		t.Fatal("删除失败")
	}
	if !dirty.Get() {
		t.Fatal("别的命令还有未保存改动时应继续提示")
	}
}

func TestAddedNoticeNamesGroup(t *testing.T) {
	dev := "开发"
	if got := library.AddedNotice(&dev); got != "已新增到「开发」，点「保存更改」后生效" {
		t.Errorf("分组提示 = %q", got)
	}
	if got := library.AddedNotice(nil); got != "已新增到未分组，点「保存更改」后生效" {
		t.Errorf("未分组提示 = %q", got)
	}
}

func TestAddCommandClearsListSearch(t *testing.T) {
	body := stripCommentLines(funcBody(t, "settings_window.go", "func (su *settingsUI) addCommand() {"))
	if !strings.Contains(body, "su.listQ.Set(\"\")") {
		t.Error("addCommand 没清空搜索框")
	}
}

func TestAddCommandKeepsGroupHidden(t *testing.T) {
	dev := "开发"
	a := newTestApp(t)
	seedTestSettings(a, config.Settings{
		Commands:     []config.Command{{ID: "C1", Name: "旧命令", Command: "echo old", Group: &dev, Notification: true}},
		GroupOrder:   []string{"开发"},
		HiddenGroups: []string{"开发"},
	})
	su := newLibraryUI(a)
	su.route.Set(library.GroupRoute("开发"))

	added := su.appendNewCommand(newCmd("N1"))
	if added.Group == nil || *added.Group != "开发" {
		t.Fatalf("新命令分组 = %v，想要 开发", added.Group)
	}
	if got := a.store.Current().HiddenGroups; len(got) != 1 || got[0] != "开发" {
		t.Fatalf("新增不该改隐藏分组: %v", got)
	}
}
