// 分组排序与显隐，复刻旧版 CommandsManager.managedGroupNames / sortedGroupNames / normalizedHiddenGroups。
package palette

import (
	"strings"

	"menubar-executor/internal/config"
)

// NormalizedHiddenGroups 去空白、去重、保序，与旧版 normalizedHiddenGroups 一致。
func NormalizedHiddenGroups(hidden []string) []string {
	out := make([]string, 0, len(hidden))
	seen := make(map[string]bool, len(hidden))
	for _, raw := range hidden {
		name := strings.TrimSpace(raw)
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		out = append(out, name)
	}
	return out
}

// SetGroupHidden 返回设置某分组显隐后的 hiddenGroups。
func SetGroupHidden(hidden []string, group string, hide bool) []string {
	out := NormalizedHiddenGroups(hidden)
	name := strings.TrimSpace(group)
	if name == "" {
		return out
	}
	for i, g := range out {
		if g == name {
			if hide {
				return out
			}
			return append(out[:i], out[i+1:]...)
		}
	}
	if hide {
		return append(out, name)
	}
	return out
}

// ManagedGroupNames 列出设置页要管理的全部分组：先取 groupOrder 里的（含还没有命令的
// 空分组），再按首现序补上命令里出现、order 未列的组。对应旧版
// CommandsManager.managedGroupNames(from:groupOrder:)。
func ManagedGroupNames(commands []config.Command, groupOrder []string) []string {
	out := make([]string, 0, len(groupOrder)+len(commands))
	seen := make(map[string]bool, len(groupOrder)+len(commands))
	for _, raw := range groupOrder {
		g := config.NormalizedGroup(&raw)
		if g == nil || seen[*g] {
			continue
		}
		seen[*g] = true
		out = append(out, *g)
	}
	for i := range commands {
		g := config.NormalizedGroup(commands[i].Group)
		if g == nil || seen[*g] {
			continue
		}
		seen[*g] = true
		out = append(out, *g)
	}
	return out
}

// PruneHiddenGroups 丢掉已不存在的分组，避免删光分组后同名新建天生隐藏。
func PruneHiddenGroups(hidden []string, commands []config.Command, groupOrder []string) []string {
	valid := make(map[string]bool)
	for _, g := range ManagedGroupNames(commands, groupOrder) {
		valid[g] = true
	}
	out := make([]string, 0, len(hidden))
	for _, g := range NormalizedHiddenGroups(hidden) {
		if valid[g] {
			out = append(out, g)
		}
	}
	return out
}

// MoveGroup 把 group 在 order 中移动 delta 位；order 不含该组时先补全。
func MoveGroup(order []string, commands []config.Command, group string, delta int) []string {
	full := ManagedGroupNames(commands, order)
	idx := -1
	for i, g := range full {
		if g == group {
			idx = i
			break
		}
	}
	if idx < 0 {
		return order
	}
	target := idx + delta
	if target < 0 || target >= len(full) {
		return full
	}
	full[idx], full[target] = full[target], full[idx]
	return full
}

// MoveGroupBefore 把 drag 挪到 target 之前（拖拽排序）。列表取自
// ManagedGroupNames，命令里新增但 groupOrder 还没写进去的组也能参与拖拽；
// target 不存在时原样返回（对应旧版 CommandsManager.movingGroup 的 guard）。
func MoveGroupBefore(order []string, commands []config.Command, drag, target string) []string {
	if drag == target {
		return order
	}
	full := ManagedGroupNames(commands, order)
	out := make([]string, 0, len(full))
	found, placed := false, false
	for _, name := range full {
		if name == drag {
			found = true
			continue
		}
		if name == target {
			out = append(out, drag)
			placed = true
		}
		out = append(out, name)
	}
	if !found || !placed {
		return order
	}
	return out
}

// IsGroupHidden 判断某分组是否在 hiddenGroups 中（未分组返回 false）。
func IsGroupHidden(hidden []string, group *string) bool {
	if group == nil {
		return false
	}
	for _, g := range hidden {
		if g == *group {
			return true
		}
	}
	return false
}
