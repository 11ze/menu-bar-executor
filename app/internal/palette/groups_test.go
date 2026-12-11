package palette

import (
	"reflect"
	"testing"

	"menubar-executor/internal/config"
)

func g(s string) *string { return &s }

func TestGroupNamesOrder(t *testing.T) {
	cmds := []config.Command{
		{Name: "a", Group: g("Git")},
		{Name: "b", Group: g("运维")},
		{Name: "c"},
		{Name: "d", Group: g("Git")},
	}
	if got, want := GroupNames(cmds, nil), []string{"Git", "运维"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("appearance order: got %v want %v", got, want)
	}
	if got, want := GroupNames(cmds, []string{"运维", "Git"}), []string{"运维", "Git"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("groupOrder: got %v want %v", got, want)
	}
	// groupOrder 里不存在的组被忽略，剩余组按出现序补齐。
	if got, want := GroupNames(cmds, []string{"运维", "不存在"}), []string{"运维", "Git"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("partial order: got %v want %v", got, want)
	}
}

func TestNormalizedHiddenGroups(t *testing.T) {
	got := NormalizedHiddenGroups([]string{" Git ", "", "Git", "运维"})
	if want := []string{"Git", "运维"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestSetGroupHidden(t *testing.T) {
	if got := SetGroupHidden(nil, " Git ", true); !reflect.DeepEqual(got, []string{"Git"}) {
		t.Fatalf("hide: %v", got)
	}
	if got := SetGroupHidden([]string{"Git", "运维"}, "Git", false); !reflect.DeepEqual(got, []string{"运维"}) {
		t.Fatalf("show: %v", got)
	}
	if got := SetGroupHidden([]string{"Git"}, "", true); !reflect.DeepEqual(got, []string{"Git"}) {
		t.Fatalf("empty group: %v", got)
	}
}

func TestPruneHiddenGroups(t *testing.T) {
	cmds := []config.Command{{Name: "a", Group: g("Git")}}
	got := PruneHiddenGroups([]string{"Git", "已删组"}, cmds, nil)
	if want := []string{"Git"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestMoveGroup(t *testing.T) {
	cmds := []config.Command{
		{Name: "a", Group: g("A")},
		{Name: "b", Group: g("B")},
		{Name: "c", Group: g("C")},
	}
	if got, want := MoveGroup(nil, cmds, "C", -1), []string{"A", "C", "B"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("up: got %v want %v", got, want)
	}
	if got, want := MoveGroup(nil, cmds, "A", 1), []string{"B", "A", "C"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("down: got %v want %v", got, want)
	}
	if got, want := MoveGroup([]string{"C", "B", "A"}, cmds, "C", -1), []string{"C", "B", "A"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("edge no-op: got %v want %v", got, want)
	}
}

func TestSortedGroupsWithHiddenCommandsIncluded(t *testing.T) {
	cmds := []config.Command{
		{Name: "a", Group: g("Git"), Hidden: true},
		{Name: "b"},
	}
	// 设置页需要列出所有组（含只有隐藏命令的组）。
	if got, want := GroupNames(cmds, nil), []string{"Git"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

// 设置页分组列表要保留 groupOrder 里还没有命令的空分组（旧版 managedGroupNames）：
// 先列 groupOrder 全部，再按首现序补命令里出现但 order 未列的组。
func TestManagedGroupNamesKeepsEmptyGroups(t *testing.T) {
	cmds := []config.Command{
		{Name: "a", Group: g("Git")},
		{Name: "b", Group: g("运维")},
		{Name: "c"},
	}
	if got, want := ManagedGroupNames(cmds, []string{"新分组", "运维"}), []string{"新分组", "运维", "Git"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("empty group first: got %v want %v", got, want)
	}
	if got, want := ManagedGroupNames(cmds, nil), []string{"Git", "运维"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("no order: got %v want %v", got, want)
	}
	// 一个命令都没有时也要列出 order 里的空分组。
	if got, want := ManagedGroupNames(nil, []string{"空"}), []string{"空"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("only empty: got %v want %v", got, want)
	}
}

// 分组移动不能用「有命令的组」当全集，否则会把空分组从 groupOrder 里挤掉。
func TestMoveGroupKeepsEmptyGroups(t *testing.T) {
	cmds := []config.Command{
		{Name: "a", Group: g("A")},
		{Name: "b", Group: g("B")},
	}
	if got, want := MoveGroup([]string{"A", "空", "B"}, cmds, "空", -1), []string{"空", "A", "B"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("move empty up: got %v want %v", got, want)
	}
	if got, want := MoveGroup([]string{"A", "空", "B"}, cmds, "B", -1), []string{"A", "B", "空"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("move past empty: got %v want %v", got, want)
	}
}

// 空分组的隐藏状态也要留住：旧版 prunedHiddenGroups 用 managedGroupNames 判有效。
func TestPruneHiddenGroupsKeepsEmptyGroup(t *testing.T) {
	cmds := []config.Command{{Name: "a", Group: g("Git")}}
	got := PruneHiddenGroups([]string{"Git", "误删组", "空"}, cmds, []string{"Git", "空"})
	if want := []string{"Git", "空"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

// 命令里新增、还没写进 groupOrder 的组也要能拖；空分组同样是合法拖拽目标。
func TestMoveGroupBeforeFillsGroupOrder(t *testing.T) {
	cmds := []config.Command{
		{Name: "a", Group: g("A")},
		{Name: "b", Group: g("B")},
	}
	if got, want := MoveGroupBefore(nil, cmds, "B", "A"), []string{"B", "A"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("fill order: got %v want %v", got, want)
	}
	if got, want := MoveGroupBefore([]string{"A", "空", "B"}, cmds, "B", "空"), []string{"A", "B", "空"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("empty target: got %v want %v", got, want)
	}
	if got, want := MoveGroupBefore([]string{"A", "B"}, cmds, "B", "不存在"), []string{"A", "B"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("missing target: got %v want %v", got, want)
	}
}
