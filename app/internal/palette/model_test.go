package palette

import (
	"reflect"
	"testing"

	"menubar-executor/internal/config"
	"menubar-executor/internal/search"
)

// 内联 fixture：两个命名分组 + 一个未分组命令 + 一个隐藏命令。
func fixtureCommands() []config.Command {
	return []config.Command{
		{ID: "1", Name: "Git Status", Command: "git status", Group: g("Git")},
		{ID: "2", Name: "Deploy", Command: "make deploy", Group: g("运维")},
		{ID: "3", Name: "Git Log", Command: "git log", Group: g("Git")},
		{ID: "4", Name: "Open Editor", Command: "code ."},
		{ID: "5", Name: "Secret", Command: "rm -rf /", Hidden: true},
	}
}

// itemKinds 把 Model.Items 压成便于比较的字符串序列：
// 组头为 "+Git"，命令为 "1:Git Status#1"（ID:Name#DisplayIndex）。
func itemKinds(items []Item) []string {
	if len(items) == 0 {
		return nil
	}
	out := make([]string, 0, len(items))
	for _, it := range items {
		if it.IsCommand() {
			out = append(out, it.Command.ID+":"+it.Command.Name+"#"+itoa(it.DisplayIndex))
			continue
		}
		out = append(out, "+"+it.Header)
	}
	return out
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var b []byte
	for i > 0 {
		b = append([]byte{byte('0' + i%10)}, b...)
		i /= 10
	}
	return string(b)
}

func TestDeriveListOrder(t *testing.T) {
	m := Derive(fixtureCommands(), nil, nil, GroupVisibility{}, 0)
	want := []string{
		"+Git",
		"1:Git Status#1",
		"3:Git Log#2",
		"+运维",
		"2:Deploy#3",
		"4:Open Editor#4",
	}
	if got := itemKinds(m.Items); !reflect.DeepEqual(got, want) {
		t.Fatalf("items: got %v want %v", got, want)
	}
	// groupOrder 反转分组顺序，展示编号随之重排。
	m = Derive(fixtureCommands(), nil, []string{"运维", "Git"}, GroupVisibility{}, 0)
	want = []string{
		"+运维",
		"2:Deploy#1",
		"+Git",
		"1:Git Status#2",
		"3:Git Log#3",
		"4:Open Editor#4",
	}
	if got := itemKinds(m.Items); !reflect.DeepEqual(got, want) {
		t.Fatalf("groupOrder items: got %v want %v", got, want)
	}
}

func TestDeriveVisibility(t *testing.T) {
	cases := []struct {
		name       string
		visibility GroupVisibility
		want       []string
	}{
		{
			name: "hidden 命令始终不可见",
			want: []string{"+Git", "1:Git Status#1", "3:Git Log#2", "+运维", "2:Deploy#3", "4:Open Editor#4"},
		},
		{
			name:       "隐藏分组",
			visibility: GroupVisibility{HiddenGroups: []string{"Git"}},
			want:       []string{"+运维", "2:Deploy#1", "4:Open Editor#2"},
		},
		{
			name:       "隐藏未分组",
			visibility: GroupVisibility{HideUngrouped: true},
			want:       []string{"+Git", "1:Git Status#1", "3:Git Log#2", "+运维", "2:Deploy#3"},
		},
		{
			name:       "全部隐藏",
			visibility: GroupVisibility{HiddenGroups: []string{"Git", "运维"}, HideUngrouped: true},
			want:       nil,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := Derive(fixtureCommands(), nil, nil, tc.visibility, 0)
			if got := itemKinds(m.Items); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %v want %v", got, tc.want)
			}
			// HasAnyCommands 只看库里有命令，与过滤结果无关。
			if !m.HasAnyCommands {
				t.Fatal("HasAnyCommands 应为 true")
			}
		})
	}
	if m := Derive(nil, nil, nil, GroupVisibility{}, 0); m.HasAnyCommands {
		t.Fatal("空库 HasAnyCommands 应为 false")
	}
}

func TestDeriveMatch(t *testing.T) {
	m := Derive(fixtureCommands(), search.Prepare("git").Matches, nil, GroupVisibility{}, 0)
	want := []string{"+Git", "1:Git Status#1", "3:Git Log#2"}
	if got := itemKinds(m.Items); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
	// 无匹配时既无项也没有选中命令，但库里仍有命令。
	m = Derive(fixtureCommands(), func(string) bool { return false }, nil, GroupVisibility{}, 0)
	if len(m.Items) != 0 || m.SelectedCommand() != nil {
		t.Fatalf("期望空结果: %+v", m.Items)
	}
	if !m.HasAnyCommands {
		t.Fatal("HasAnyCommands 应为 true")
	}
}

func TestDeriveSelectedIndex(t *testing.T) {
	cases := []struct {
		name     string
		previous int
		want     string
	}{
		{name: "落在组头上跳到下一条命令", previous: 3, want: "2"},
		{name: "落在命令上保持", previous: 1, want: "1"},
		{name: "越界回到第一条命令", previous: 99, want: "1"},
		{name: "负数回到第一条命令", previous: -3, want: "1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := Derive(fixtureCommands(), nil, nil, GroupVisibility{}, tc.previous)
			sel := m.SelectedCommand()
			if sel == nil || sel.ID != tc.want {
				t.Fatalf("selected %+v want ID %q", sel, tc.want)
			}
		})
	}
}

func TestMovedUpDownSkipsHeaders(t *testing.T) {
	m := Derive(fixtureCommands(), nil, nil, GroupVisibility{}, 0) // 选中 Git Status
	down, ok := m.MovedDown()
	if !ok || down.SelectedCommand().ID != "3" {
		t.Fatalf("down: ok=%v sel=%+v", ok, down.SelectedCommand())
	}
	// 从 Git Log 继续下移必须跨过「运维」组头到达 Deploy。
	down, ok = down.MovedDown()
	if !ok || down.SelectedCommand().ID != "2" {
		t.Fatalf("down 跨组头: ok=%v sel=%+v", ok, down.SelectedCommand())
	}
	up, ok := down.MovedUp()
	if !ok || up.SelectedCommand().ID != "3" {
		t.Fatalf("up 跨组头: ok=%v sel=%+v", ok, up.SelectedCommand())
	}
	up, ok = up.MovedUp()
	if !ok || up.SelectedCommand().ID != "1" {
		t.Fatalf("up: ok=%v sel=%+v", ok, up.SelectedCommand())
	}
	if _, ok := up.MovedUp(); ok {
		t.Fatal("已在顶部，上移应返回 false")
	}
	last := m.UpdatingSelectedIndex(len(m.Items) - 1)
	if _, ok := last.MovedDown(); ok {
		t.Fatal("已在底部，下移应返回 false")
	}
	if _, ok := (Model{}).MovedUp(); ok {
		t.Fatal("空列表上移应返回 false")
	}
	if _, ok := (Model{}).MovedDown(); ok {
		t.Fatal("空列表下移应返回 false")
	}
}

func TestCommandAtQuickSelect(t *testing.T) {
	m := Derive(fixtureCommands(), nil, nil, GroupVisibility{}, 0)
	for pos, want := range map[int]string{1: "1", 2: "3", 3: "2", 4: "4"} {
		cmd := m.CommandAtQuickSelect(pos)
		if cmd == nil || cmd.ID != want {
			t.Fatalf("⌘%d: got %+v want ID %q", pos, cmd, want)
		}
	}
	for _, pos := range []int{0, -1, 5, 10} {
		if cmd := m.CommandAtQuickSelect(pos); cmd != nil {
			t.Fatalf("⌘%d 应无命令, got %+v", pos, cmd)
		}
	}
}
