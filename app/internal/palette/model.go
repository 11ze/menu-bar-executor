// Package palette 移植旧版 PaletteListModel：分组排序、选中索引回绕、⌘1–⌘9 快选。
package palette

import (
	"slices"
	"strings"

	"menubar-executor/internal/config"
)

// Item 对应 PaletteItem：组头或命令（带 1 起始的展示编号）。
type Item struct {
	Header       string
	Command      *config.Command
	DisplayIndex int
}

// IsCommand 报告该项是否命令行。
func (i Item) IsCommand() bool { return i.Command != nil }

// Model 是一次派生的不可变快照。
type Model struct {
	Items          []Item
	SelectedIndex  int
	HasAnyCommands bool
}

// GroupVisibility 对应旧版 GroupVisibility。
type GroupVisibility struct {
	HiddenGroups  []string
	HideUngrouped bool
}

func (v GroupVisibility) IsGroupHidden(group *string) bool {
	if group == nil {
		return false
	}
	for _, g := range v.HiddenGroups {
		if g == *group {
			return true
		}
	}
	return false
}

// IsCommandVisible：hidden 命令一律不可见；未分组受 hideUngrouped 控制。
func (v GroupVisibility) IsCommandVisible(c config.Command) bool {
	if c.Hidden {
		return false
	}
	g, ok := config.TrimmedGroup(c.Group)
	if !ok {
		return !v.HideUngrouped
	}
	return !slices.Contains(v.HiddenGroups, g)
}

// Derive 对应 PaletteListModel.derive：先按可见性与搜索过滤（保持原顺序），再分组。
// match 为 nil 时不过滤（空查询）。
func Derive(commands []config.Command, match func(name string) bool, groupOrder []string, visibility GroupVisibility, previousIndex int) Model {
	if len(commands) == 0 {
		return Model{}
	}
	filtered := make([]config.Command, 0, len(commands))
	for _, c := range commands {
		if !visibility.IsCommandVisible(c) {
			continue
		}
		if match != nil && !match(c.Name) {
			continue
		}
		filtered = append(filtered, c)
	}
	items := buildItems(filtered, groupOrder)
	return Model{
		Items:          items,
		SelectedIndex:  adjustedIndex(previousIndex, items),
		HasAnyCommands: true,
	}
}

func buildItems(filtered []config.Command, groupOrder []string) []Item {
	if len(filtered) == 0 {
		return nil
	}
	grouped := make(map[string][]int, 8)
	var firstSeen []string
	var ungrouped []int
	for i := range filtered {
		g, ok := config.TrimmedGroup(filtered[i].Group)
		if !ok {
			ungrouped = append(ungrouped, i)
			continue
		}
		if _, exists := grouped[g]; !exists {
			firstSeen = append(firstSeen, g)
		}
		grouped[g] = append(grouped[g], i)
	}

	ordered := make([]string, 0, len(firstSeen))
	placed := make(map[string]bool, len(firstSeen))
	for _, raw := range groupOrder {
		name := strings.TrimSpace(raw)
		if name == "" || placed[name] {
			continue
		}
		if _, ok := grouped[name]; ok {
			placed[name] = true
			ordered = append(ordered, name)
		}
	}
	for _, name := range firstSeen {
		if !placed[name] {
			ordered = append(ordered, name)
		}
	}

	items := make([]Item, 0, len(filtered)+len(ordered))
	displayIndex := 1
	for _, g := range ordered {
		items = append(items, Item{Header: g})
		for _, idx := range grouped[g] {
			items = append(items, Item{Command: &filtered[idx], DisplayIndex: displayIndex})
			displayIndex++
		}
	}
	for _, idx := range ungrouped {
		items = append(items, Item{Command: &filtered[idx], DisplayIndex: displayIndex})
		displayIndex++
	}
	return items
}

// SelectedCommand 返回当前选中命令，越界返回 nil。
func (m Model) SelectedCommand() *config.Command {
	if m.SelectedIndex < 0 || m.SelectedIndex >= len(m.Items) {
		return nil
	}
	return m.Items[m.SelectedIndex].Command
}

// UpdatingSelectedIndex 替换选中索引。
func (m Model) UpdatingSelectedIndex(index int) Model {
	return Model{Items: m.Items, SelectedIndex: index, HasAnyCommands: m.HasAnyCommands}
}

// CommandAtQuickSelect 按展示编号 1–9 反查。
func (m Model) CommandAtQuickSelect(position int) *config.Command {
	if position < 1 || position > 9 {
		return nil
	}
	for _, it := range m.Items {
		if it.IsCommand() && it.DisplayIndex == position {
			return it.Command
		}
	}
	return nil
}

// MovedUp 向上跳组头；到顶返回 nil。
func (m Model) MovedUp() (Model, bool) {
	if len(m.Items) == 0 {
		return m, false
	}
	index := min(m.SelectedIndex-1, len(m.Items)-1)
	for index >= 0 && !m.Items[index].IsCommand() {
		index--
	}
	if index < 0 {
		return m, false
	}
	return m.UpdatingSelectedIndex(index), true
}

// MovedDown 向下跳组头；到底返回 nil。
func (m Model) MovedDown() (Model, bool) {
	if len(m.Items) == 0 {
		return m, false
	}
	index := max(m.SelectedIndex+1, 0)
	for index < len(m.Items) && !m.Items[index].IsCommand() {
		index++
	}
	if index >= len(m.Items) {
		return m, false
	}
	return m.UpdatingSelectedIndex(index), true
}

// GroupNames 返回按当前排序出现过的命名分组（去重、保持顺序），即
// managedGroupNames 中真正有命令的那些，对应旧版 CommandsManager.sortedGroupNames：
// 空分组不出现在这里（它们只属于设置页的管理列表）。
func GroupNames(commands []config.Command, groupOrder []string) []string {
	hasCommand := make(map[string]bool, len(commands))
	for i := range commands {
		if g, ok := config.TrimmedGroup(commands[i].Group); ok {
			hasCommand[g] = true
		}
	}
	var names []string
	for _, name := range ManagedGroupNames(commands, groupOrder) {
		if hasCommand[name] {
			names = append(names, name)
		}
	}
	return names
}

func adjustedIndex(previous int, items []Item) int {
	if len(items) == 0 {
		return 0
	}
	start := 0
	if previous >= 0 && previous < len(items) {
		start = previous
	}
	for i := start; i < len(items); i++ {
		if items[i].IsCommand() {
			return i
		}
	}
	for i := 0; i < start; i++ {
		if items[i].IsCommand() {
			return i
		}
	}
	return 0
}
