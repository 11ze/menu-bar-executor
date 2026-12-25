package library

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"menubar-executor/internal/config"
)

const (
	idA = "11111111-1111-4111-8111-111111111111"
	idB = "22222222-2222-4222-8222-222222222222"
	idC = "33333333-3333-4333-8333-333333333333"
	idN = "44444444-4444-4444-8444-444444444444"
)

func strPtr(s string) *string { return &s }

func cmd(id, name string, group ...string) config.Command {
	c := config.Command{ID: id, Name: name, Command: "echo " + name, Notification: true}
	if len(group) > 0 && group[0] != "" {
		g := group[0]
		c.Group = &g
	}
	return c
}

func idsOf(cmds []config.Command) []string {
	out := make([]string, len(cmds))
	for i, c := range cmds {
		out[i] = c.ID
	}
	return out
}

type memStore struct {
	cur    config.Settings
	writes int
	err    error
}

func (m *memStore) update(fn func(*config.Settings)) (config.Settings, error) {
	if m.err != nil {
		return config.Settings{}, m.err
	}
	next := config.CloneSettings(m.cur)
	fn(&next)
	m.cur = next
	m.writes++
	return config.CloneSettings(m.cur), nil
}

func TestRouteSemanticsAndFiltering(t *testing.T) {
	all := AllRoute()
	if !all.IsCommands() || all.GroupName() != "" {
		t.Fatalf("AllRoute = %+v", all)
	}
	if got := all.ListTitle(""); got != "全部命令" {
		t.Errorf("AllRoute title = %q", got)
	}
	if got := all.ListTitle("git"); got != "搜索结果" {
		t.Errorf("AllRoute search title = %q", got)
	}
	if got := all.ListPlaceholder(); got != "搜索全部命令" {
		t.Errorf("AllRoute placeholder = %q", got)
	}

	grp := GroupRoute("开发")
	if !grp.IsCommands() || grp.GroupName() != "开发" {
		t.Fatalf("GroupRoute = %+v", grp)
	}
	if got := grp.ListTitle("echo"); got != "「开发」搜索结果" {
		t.Errorf("GroupRoute search title = %q", got)
	}
	if got := grp.ListPlaceholder(); got != "在「开发」中搜索" {
		t.Errorf("GroupRoute placeholder = %q", got)
	}

	ungrouped := UngroupedRoute()
	if !ungrouped.IsCommands() || ungrouped.GroupName() != "" {
		t.Fatalf("UngroupedRoute = %+v", ungrouped)
	}
	if got := ungrouped.ListTitle(""); got != "未分组" {
		t.Errorf("UngroupedRoute title = %q", got)
	}

	if HistoryRoute().IsCommands() || SettingsRoute().IsCommands() {
		t.Fatal("History/Settings should not be commands routes")
	}

	devCmd := cmd(idA, "构建", "开发")
	plainCmd := cmd(idB, "清理")
	if !grp.MatchesCommand(devCmd, "") || grp.MatchesCommand(plainCmd, "") {
		t.Error("GroupRoute should match only commands in its group")
	}
	if ungrouped.MatchesCommand(devCmd, "") || !ungrouped.MatchesCommand(plainCmd, "") {
		t.Error("UngroupedRoute should match only ungrouped commands")
	}
	if !all.MatchesCommand(devCmd, "开发") {
		t.Error("AllRoute query should match group name")
	}
	if grp.MatchesCommand(devCmd, "开发") {
		t.Error("GroupRoute query should not match just because group name matches")
	}
	if r := RouteForCommand(devCmd, true); r != GroupRoute("开发") {
		t.Errorf("RouteForCommand grouped = %+v", r)
	}
	if r := RouteForCommand(plainCmd, true); r != UngroupedRoute() {
		t.Errorf("RouteForCommand ungrouped with groups = %+v", r)
	}
	if r := RouteForCommand(plainCmd, false); r != AllRoute() {
		t.Errorf("RouteForCommand ungrouped without groups = %+v", r)
	}
}

func TestPerCommandDirtySaveOneAndUndo(t *testing.T) {
	initial := config.Settings{Commands: []config.Command{cmd(idA, "第一条"), cmd(idB, "第二条")}}
	store := &memStore{cur: config.CloneSettings(initial)}
	st := New(initial)
	if st.Dirty() || st.DirtyCount() != 0 {
		t.Fatal("fresh state should be clean")
	}

	st.EditDraft(cmd(idA, "第一条改"))
	st.EditDraft(cmd(idB, "第二条改"))
	if !st.IsDirty(idA) || !st.IsDirty(idB) || st.DirtyCount() != 2 {
		t.Fatalf("expected 2 dirty commands, got %d", st.DirtyCount())
	}

	saved, err := st.SaveOne(idA, store.update)
	if err != nil || !saved || store.writes != 1 {
		t.Fatalf("SaveOne = (%v, %v), writes=%d", saved, err, store.writes)
	}
	if store.cur.Commands[0].Name != "第一条改" || store.cur.Commands[1].Name != "第二条" {
		t.Fatalf("persisted = %+v, want only idA updated", store.cur.Commands)
	}
	if st.Baseline().Commands[1].Name != "第二条" {
		t.Fatalf("baseline leaked idB draft: %+v", st.Baseline().Commands)
	}
	if st.IsDirty(idA) || !st.IsDirty(idB) || st.DirtyCount() != 1 {
		t.Fatalf("dirty state mismatch after SaveOne")
	}
	if saved, err := st.SaveOne(idA, store.update); err != nil || saved || store.writes != 1 {
		t.Fatalf("clean SaveOne should be no-op: saved=%v err=%v writes=%d", saved, err, store.writes)
	}

	res := st.UndoOne(idB)
	if !res.OK || res.Removed || res.Restored.Name != "第二条" || st.Dirty() {
		t.Fatalf("UndoOne = %+v, dirty=%v", res, st.Dirty())
	}
}

func TestAddUndoDeleteAndSaveOneNewCommand(t *testing.T) {
	initial := config.Settings{
		Commands:   []config.Command{cmd(idA, "旧命令", "开发")},
		GroupOrder: []string{"开发"},
	}
	store := &memStore{cur: config.CloneSettings(initial)}
	st := New(initial)

	added := st.AddCommand(cmd(idN, "新命令"), GroupRoute("开发"))
	if added.Group == nil || *added.Group != "开发" {
		t.Fatalf("new command should inherit route group, got %v", added.Group)
	}
	if !st.IsNew(idN) || !st.IsDirty(idN) || st.IsDirty(idA) || st.DirtyCount() != 1 {
		t.Fatalf("unexpected dirty state after AddCommand")
	}
	if len(st.Baseline().Commands) != 1 {
		t.Fatalf("baseline should not contain unsaved new command")
	}

	undo := st.UndoOne(idN)
	if !undo.OK || !undo.Removed || undo.NextSelectedID != idA || st.Dirty() || len(st.Drafts()) != 1 {
		t.Fatalf("UndoOne new = %+v, dirty=%v", undo, st.Dirty())
	}

	// 删除未保存的新增行不得触碰持久化层，即使底层存储报错也应允许移除草稿。
	st.AddCommand(cmd(idN, "新命令"), AllRoute())
	st.EditDraft(cmd(idA, "旧命令改", "开发"))
	store.err = config.ErrBrokenSettings
	deleted, err := st.Delete(idN, store.update)
	if err != nil || !deleted || store.writes != 0 {
		t.Fatalf("Delete new = (%v, %v), writes=%d", deleted, err, store.writes)
	}
	store.err = nil
	if draftA, ok := st.Draft(idA); !ok || draftA.Name != "旧命令改" || !st.IsDirty(idA) {
		t.Fatalf("Delete dropped draft edit on idA: %+v", draftA)
	}

	st.AddCommand(cmd(idN, "新命令2"), AllRoute())
	saved, err := st.SaveOne(idN, store.update)
	if err != nil || !saved {
		t.Fatalf("SaveOne new = (%v, %v)", saved, err)
	}
	if !slices.Equal(idsOf(store.cur.Commands), []string{idA, idN}) || store.cur.Commands[0].Name != "旧命令" {
		t.Fatalf("SaveOne new persisted = %+v", store.cur.Commands)
	}
	if st.IsNew(idN) || st.IsDirty(idN) || !st.IsDirty(idA) {
		t.Fatalf("dirty state mismatch after saving new command")
	}
}

func TestImmediateGroupAndReorderSkipUnsavedEditsAndPreserveExternalFields(t *testing.T) {
	initial := config.Settings{
		Commands:   []config.Command{cmd(idA, "第一条", "开发"), cmd(idB, "第二条", "运维"), cmd(idC, "第三条")},
		GroupOrder: []string{"开发", "运维"},
	}
	store := &memStore{cur: config.CloneSettings(initial)}
	st := New(initial)
	st.EditDraft(cmd(idA, "第一条未保存", "开发"))

	fail := errors.New("disk full")
	store.err = fail
	if _, err := st.CreateGroup("测试", store.update); !errors.Is(err, fail) {
		t.Fatalf("expected error, got %v", err)
	}
	if slices.Contains(st.GroupNames(), "测试") {
		t.Fatal("failed CreateGroup mutated state")
	}
	if _, err := st.RenameGroup("开发", "研发", store.update); !errors.Is(err, fail) {
		t.Fatalf("expected error, got %v", err)
	}
	if !slices.Contains(st.GroupNames(), "开发") {
		t.Fatal("failed RenameGroup mutated state")
	}
	store.err = nil

	// 模拟命令库打开期间，面板拖拽改写了 store 中的 PaletteResized。
	store.cur.PaletteResized = true

	res, err := st.MoveCommandTo(idC, idA, true, store.update)
	if err != nil || !res.Moved || !res.GroupChanged || res.TargetGroup != "开发" {
		t.Fatalf("MoveCommandTo = (%+v, %v)", res, err)
	}
	if !store.cur.PaletteResized || !st.Baseline().PaletteResized {
		t.Fatal("library write overwrote external PaletteResized flag")
	}
	if !slices.Equal(idsOf(store.cur.Commands), []string{idA, idC, idB}) {
		t.Fatalf("order = %v, want [A C B]", idsOf(store.cur.Commands))
	}
	if store.cur.Commands[0].Name != "第一条" {
		t.Fatalf("reorder leaked unsaved edit on idA: %q", store.cur.Commands[0].Name)
	}
	if store.cur.Commands[1].Group == nil || *store.cur.Commands[1].Group != "开发" {
		t.Fatalf("cross-group drag did not update group: %+v", store.cur.Commands[1].Group)
	}
	if dA, _ := st.Draft(idA); dA.Name != "第一条未保存" || !st.IsDirty(idA) {
		t.Fatalf("idA draft lost after reorder: %+v", dA)
	}

	if renamed, err := st.RenameGroup("开发", "研发", store.update); err != nil || !renamed {
		t.Fatalf("RenameGroup = (%v, %v)", renamed, err)
	}
	if store.cur.Commands[0].Name != "第一条" || *store.cur.Commands[0].Group != "研发" {
		t.Fatalf("RenameGroup persisted = %+v", store.cur.Commands[0])
	}
	if dA, _ := st.Draft(idA); dA.Name != "第一条未保存" || *dA.Group != "研发" || !st.IsDirty(idA) {
		t.Fatalf("RenameGroup draft = %+v", dA)
	}

	if _, err := st.RenameGroup("研发", "运维", store.update); !errors.Is(err, ErrGroupExists) {
		t.Fatalf("expected ErrGroupExists, got %v", err)
	}

	if err := st.SetGroupVisible("研发", false, store.update); err != nil {
		t.Fatal(err)
	}
	if err := st.DeleteGroup("研发", store.update); err != nil {
		t.Fatal(err)
	}
	if store.cur.Commands[0].Group != nil || slices.Contains(store.cur.HiddenGroups, "研发") {
		t.Fatalf("DeleteGroup did not clear group/hidden: %+v", store.cur)
	}
	if dA, _ := st.Draft(idA); dA.Group != nil || dA.Name != "第一条未保存" || !st.IsDirty(idA) {
		t.Fatalf("DeleteGroup draft = %+v", dA)
	}
}

func TestUpdatePrefsAndSaveAll(t *testing.T) {
	initial := config.Settings{Commands: []config.Command{cmd(idA, "第一条")}}
	store := &memStore{cur: config.CloneSettings(initial)}
	st := New(initial)
	st.EditDraft(cmd(idA, "第一条未保存"))
	st.AddCommand(cmd(idN, "新增未保存"), AllRoute())
	store.cur.PaletteResized = true

	err := st.UpdatePrefs(func(s *config.Settings) {
		s.LaunchAtLogin = true
	}, store.update)
	if err != nil {
		t.Fatal(err)
	}
	if !store.cur.LaunchAtLogin || !store.cur.PaletteResized || len(store.cur.Commands) != 1 || store.cur.Commands[0].Name != "第一条" {
		t.Fatalf("UpdatePrefs leaked drafts or dropped external fields: %+v", store.cur)
	}
	if st.DirtyCount() != 2 || len(st.Drafts()) != 2 {
		t.Fatalf("UpdatePrefs dropped drafts: count=%d", st.DirtyCount())
	}

	err = st.SaveAll(func(s *config.Settings) {
		s.DefaultInputSource = strPtr("com.apple.keylayout.ABC")
	}, store.update)
	if err != nil {
		t.Fatal(err)
	}
	if st.Dirty() || !store.cur.PaletteResized || len(store.cur.Commands) != 2 || store.cur.Commands[0].Name != "第一条未保存" {
		t.Fatalf("SaveAll result mismatch: dirty=%v cur=%+v", st.Dirty(), store.cur)
	}
}

func BenchmarkIsCommandDirty200(b *testing.B) {
	cmds := make([]config.Command, 200)
	for i := range cmds {
		cmds[i] = config.Command{
			ID:      fmt.Sprintf("%08X-0000-0000-0000-%012d", i, i),
			Name:    fmt.Sprintf("Command %d", i),
			Command: "echo hi",
		}
	}
	st := New(config.Settings{Commands: cmds})
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for j := range cmds {
			_ = st.IsCommandDirty(cmds[j])
		}
	}
}
