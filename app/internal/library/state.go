package library

import (
	"errors"
	"slices"
	"strings"

	"menubar-executor/internal/config"
	"menubar-executor/internal/palette"
)

var ErrGroupExists = errors.New("group already exists")

type UpdateFunc func(func(*config.Settings)) (config.Settings, error)

type UndoResult struct {
	Restored       config.Command
	Removed        bool
	NextSelectedID string
	OK             bool
}

type MoveResult struct {
	Moved        bool
	GroupChanged bool
	TargetGroup  string
}

// State 持有已提交基线与草稿列表，通过增量 UpdateFunc 只写回命令库负责的字段，
// 避免覆盖外部更新的 PaletteResized 等配置，并保证未保存草稿不随局部操作落盘。
type State struct {
	baseline      config.Settings
	baselineByID  map[string]config.Command
	baselineSnaps map[string]commandSnap
	drafts        []config.Command
}

func New(st config.Settings) *State {
	s := &State{}
	s.Reset(st)
	return s
}

func (s *State) Reset(st config.Settings) {
	s.baseline = config.CloneSettings(st)
	s.drafts = config.CloneCommands(st.Commands)
	s.rebuildBaselineIndex()
}

func (s *State) rebuildBaselineIndex() {
	n := len(s.baseline.Commands)
	byID := make(map[string]config.Command, n)
	snaps := make(map[string]commandSnap, n)
	for i := range s.baseline.Commands {
		c := s.baseline.Commands[i]
		byID[c.ID] = c
		snaps[c.ID] = snapOf(c)
	}
	s.baselineByID = byID
	s.baselineSnaps = snaps
}

func (s *State) Baseline() config.Settings {
	return config.CloneSettings(s.baseline)
}

func (s *State) Drafts() []config.Command {
	return config.CloneCommands(s.drafts)
}

func (s *State) Draft(id string) (config.Command, bool) {
	i := s.IndexOf(id)
	if i < 0 {
		return config.Command{}, false
	}
	return config.CloneCommand(s.drafts[i]), true
}

func (s *State) IndexOf(id string) int {
	for i := range s.drafts {
		if s.drafts[i].ID == id {
			return i
		}
	}
	return -1
}

func (s *State) GroupNames() []string {
	// 纳入 drafts 中的分组，使归入某组的未保存新增命令在侧栏可见。
	all := make([]config.Command, 0, len(s.baseline.Commands)+len(s.drafts))
	all = append(all, s.baseline.Commands...)
	all = append(all, s.drafts...)
	return palette.ManagedGroupNames(all, s.baseline.GroupOrder)
}

func (s *State) IsGroupVisible(name string) bool {
	return !palette.IsGroupHidden(s.baseline.HiddenGroups, &name)
}

func (s *State) IsUngroupedVisible() bool {
	return !s.baseline.HideUngrouped
}

func (s *State) IsNew(id string) bool {
	_, ok := s.baselineCmd(id)
	return !ok
}

func (s *State) IsDirty(id string) bool {
	i := s.IndexOf(id)
	if i < 0 {
		return false
	}
	return s.IsCommandDirty(s.drafts[i])
}

// IsCommandDirty 接收 UI 信号实时值与基线比对，避免在视图层复制比对规则。
func (s *State) IsCommandDirty(c config.Command) bool {
	saved, ok := s.baselineSnaps[c.ID]
	if !ok {
		return true
	}
	return snapOf(c) != saved
}

func (s *State) DirtyCount() int {
	n := 0
	for _, c := range s.drafts {
		if s.IsCommandDirty(c) {
			n++
		}
	}
	return n
}

func (s *State) Dirty() bool {
	return s.DirtyCount() > 0
}

func (s *State) EditDraft(cmd config.Command) bool {
	i := s.IndexOf(cmd.ID)
	if i < 0 {
		return false
	}
	s.drafts[i] = normalizeCommand(cmd)
	return true
}

func (s *State) AddCommand(cmd config.Command, route Route) config.Command {
	c := normalizeCommand(cmd)
	if g := route.GroupName(); g != "" {
		c.Group = &g
	}
	s.drafts = append(s.drafts, c)
	return config.CloneCommand(c)
}

func (s *State) SaveOne(id string, update UpdateFunc) (bool, error) {
	i := s.IndexOf(id)
	if i < 0 || !s.IsDirty(id) {
		return false, nil
	}
	nextCmds := s.commandsWithOne(id)
	if err := s.commit(update, func(st *config.Settings) {
		st.Commands = nextCmds
	}); err != nil {
		return false, err
	}
	s.drafts[i] = normalizeCommand(s.drafts[i])
	return true, nil
}

func (s *State) SaveAll(mutatePrefs func(*config.Settings), update UpdateFunc) error {
	nextCmds := make([]config.Command, len(s.drafts))
	for i, c := range s.drafts {
		nextCmds[i] = normalizeCommand(c)
	}
	if err := s.commit(update, func(st *config.Settings) {
		st.Commands = nextCmds
		if mutatePrefs != nil {
			mutatePrefs(st)
		}
	}); err != nil {
		return err
	}
	s.drafts = config.CloneCommands(nextCmds)
	return nil
}

func (s *State) UndoOne(id string) UndoResult {
	i := s.IndexOf(id)
	if i < 0 || !s.IsDirty(id) {
		return UndoResult{}
	}
	if saved, ok := s.baselineCmd(id); ok {
		s.drafts[i] = config.CloneCommand(saved)
		return UndoResult{Restored: config.CloneCommand(saved), NextSelectedID: id, OK: true}
	}
	s.drafts = append(s.drafts[:i], s.drafts[i+1:]...)
	return UndoResult{Removed: true, NextSelectedID: nearbyID(s.drafts, i), OK: true}
}

func (s *State) Delete(id string, update UpdateFunc) (bool, error) {
	i := s.IndexOf(id)
	if i < 0 {
		return false, nil
	}
	if !s.IsNew(id) {
		if err := s.commit(update, func(st *config.Settings) {
			st.Commands = withoutID(st.Commands, id)
		}); err != nil {
			return false, err
		}
	}
	s.drafts = append(s.drafts[:i], s.drafts[i+1:]...)
	return true, nil
}

func (s *State) UpdatePrefs(mutate func(*config.Settings), update UpdateFunc) error {
	return s.commit(update, func(st *config.Settings) {
		if mutate != nil {
			mutate(st)
		}
	})
}

func (s *State) CreateGroup(name string, update UpdateFunc) (bool, error) {
	name = strings.TrimSpace(name)
	if name == "" || slices.Contains(s.baseline.GroupOrder, name) {
		return false, nil
	}
	err := s.commit(update, func(st *config.Settings) {
		if !slices.Contains(st.GroupOrder, name) {
			st.GroupOrder = append(st.GroupOrder, name)
		}
	})
	return err == nil, err
}

func (s *State) RenameGroup(oldName, newName string, update UpdateFunc) (bool, error) {
	newName = strings.TrimSpace(newName)
	if newName == "" || newName == oldName {
		return false, nil
	}
	if slices.Contains(s.baseline.GroupOrder, newName) {
		return false, ErrGroupExists
	}
	if err := s.commit(update, func(st *config.Settings) {
		for i, g := range st.GroupOrder {
			if g == oldName {
				st.GroupOrder[i] = newName
			}
		}
		for i, g := range st.HiddenGroups {
			if g == oldName {
				st.HiddenGroups[i] = newName
			}
		}
		renameGroupIn(st.Commands, oldName, newName)
	}); err != nil {
		return false, err
	}
	renameGroupIn(s.drafts, oldName, newName)
	return true, nil
}

func (s *State) DeleteGroup(name string, update UpdateFunc) error {
	if err := s.commit(update, func(st *config.Settings) {
		order := make([]string, 0, len(st.GroupOrder))
		for _, g := range st.GroupOrder {
			if g != name {
				order = append(order, g)
			}
		}
		st.GroupOrder = order
		renameGroupIn(st.Commands, name, "")
		st.HiddenGroups = palette.PruneHiddenGroups(st.HiddenGroups, st.Commands, order)
	}); err != nil {
		return err
	}
	renameGroupIn(s.drafts, name, "")
	return nil
}

func (s *State) SetGroupVisible(name string, visible bool, update UpdateFunc) error {
	return s.commit(update, func(st *config.Settings) {
		st.HiddenGroups = palette.SetGroupHidden(st.HiddenGroups, name, !visible)
	})
}

func (s *State) MoveGroup(name string, delta int, update UpdateFunc) (bool, error) {
	return s.commitGroupOrder(palette.MoveGroup(s.baseline.GroupOrder, s.baseline.Commands, name, delta), update)
}

func (s *State) MoveGroupBefore(drag, target string, update UpdateFunc) (bool, error) {
	return s.commitGroupOrder(palette.MoveGroupBefore(s.baseline.GroupOrder, s.baseline.Commands, drag, target), update)
}

func (s *State) commitGroupOrder(order []string, update UpdateFunc) (bool, error) {
	if slices.Equal(order, s.baseline.GroupOrder) {
		return false, nil
	}
	err := s.commit(update, func(st *config.Settings) {
		st.GroupOrder = order
	})
	return err == nil, err
}

func (s *State) MoveCommandToGroup(id, group string, update UpdateFunc) (bool, error) {
	i := s.IndexOf(id)
	if i < 0 {
		return false, nil
	}
	group = strings.TrimSpace(group)
	if trimmedGroup(s.drafts[i].Group) == group {
		return false, nil
	}
	if !s.IsNew(id) {
		if err := s.commit(update, func(st *config.Settings) {
			setGroupIn(st.Commands, id, group)
		}); err != nil {
			return false, err
		}
	}
	s.drafts[i].Group = groupPtr(group)
	return true, nil
}

func (s *State) MoveCommandTo(dragID, targetID string, after bool, update UpdateFunc) (MoveResult, error) {
	from, to := s.IndexOf(dragID), s.IndexOf(targetID)
	if from < 0 || to < 0 || from == to {
		return MoveResult{}, nil
	}
	targetGroup := trimmedGroup(s.drafts[to].Group)
	if after {
		to++
	}
	groupChanged := trimmedGroup(s.drafts[from].Group) != targetGroup

	nextDrafts := moveCommandIndex(config.CloneCommands(s.drafts), from, to)
	if groupChanged {
		setGroupIn(nextDrafts, dragID, targetGroup)
	}

	if !s.IsNew(dragID) {
		if err := s.commit(update, func(st *config.Settings) {
			if groupChanged {
				setGroupIn(st.Commands, dragID, targetGroup)
			}
			st.Commands = orderLike(nextDrafts, st.Commands)
		}); err != nil {
			return MoveResult{}, err
		}
	}
	s.drafts = nextDrafts
	return MoveResult{Moved: true, GroupChanged: groupChanged, TargetGroup: targetGroup}, nil
}

func (s *State) ExportSettings() config.Settings {
	out := config.CloneSettings(s.baseline)
	out.Commands = make([]config.Command, len(s.drafts))
	for i, c := range s.drafts {
		out.Commands[i] = normalizeCommand(c)
	}
	return out
}

func (s *State) commit(update UpdateFunc, mutate func(*config.Settings)) error {
	committed, err := update(mutate)
	if err != nil {
		return err
	}
	s.baseline = config.CloneSettings(committed)
	s.rebuildBaselineIndex()
	return nil
}

func (s *State) commandsWithOne(id string) []config.Command {
	out := make([]config.Command, 0, len(s.drafts)+1)
	seen := make(map[string]bool, len(s.drafts))
	for _, c := range s.drafts {
		seen[c.ID] = true
		saved, ok := s.baselineCmd(c.ID)
		if c.ID == id {
			out = append(out, normalizeCommand(c))
			continue
		}
		if ok {
			out = append(out, config.CloneCommand(saved))
		}
	}
	for _, b := range s.baseline.Commands {
		if !seen[b.ID] {
			out = append(out, config.CloneCommand(b))
		}
	}
	return out
}

func (s *State) baselineCmd(id string) (config.Command, bool) {
	c, ok := s.baselineByID[id]
	return c, ok
}

// commandSnap 仅比对检查器可编辑的字段：分组由侧栏/拖拽即时落盘，不进入未保存比对。
type commandSnap struct {
	name, command, dir                        string
	notification, autoExecute, hidden, direct bool
}

func snapOf(c config.Command) commandSnap {
	dir := ""
	if c.WorkingDirectory != nil {
		dir = strings.TrimSpace(*c.WorkingDirectory)
	}
	return commandSnap{
		name:         c.Name,
		command:      c.Command,
		dir:          dir,
		notification: c.Notification,
		autoExecute:  c.AutoExecute,
		hidden:       c.Hidden,
		direct:       c.DirectExecution,
	}
}

func normalizeCommand(c config.Command) config.Command {
	out := config.CloneCommand(c)
	out.Group = config.NormalizedGroup(out.Group)
	if out.WorkingDirectory != nil {
		d := strings.TrimSpace(*out.WorkingDirectory)
		if d == "" {
			out.WorkingDirectory = nil
		} else {
			out.WorkingDirectory = &d
		}
	}
	return out
}

func groupPtr(group string) *string {
	if group == "" {
		return nil
	}
	g := group
	return &g
}

func renameGroupIn(cmds []config.Command, oldName, newName string) {
	for i := range cmds {
		if trimmedGroup(cmds[i].Group) == oldName {
			cmds[i].Group = groupPtr(newName)
		}
	}
}

func setGroupIn(cmds []config.Command, id, group string) {
	for i := range cmds {
		if cmds[i].ID == id {
			cmds[i].Group = groupPtr(group)
			return
		}
	}
}

func withoutID(cmds []config.Command, id string) []config.Command {
	out := make([]config.Command, 0, len(cmds))
	for _, c := range cmds {
		if c.ID != id {
			out = append(out, c)
		}
	}
	return out
}

func moveCommandIndex(cmds []config.Command, from, to int) []config.Command {
	item := cmds[from]
	if from < to {
		to--
	}
	rest := append(cmds[:from], cmds[from+1:]...)
	if to < 0 {
		to = 0
	}
	if to > len(rest) {
		to = len(rest)
	}
	out := make([]config.Command, 0, len(rest)+1)
	out = append(out, rest[:to]...)
	out = append(out, item)
	out = append(out, rest[to:]...)
	return out
}

func orderLike(order, cmds []config.Command) []config.Command {
	byID := make(map[string]config.Command, len(cmds))
	for _, c := range cmds {
		byID[c.ID] = c
	}
	out := make([]config.Command, 0, len(cmds))
	for _, o := range order {
		if c, ok := byID[o.ID]; ok {
			out = append(out, c)
			delete(byID, o.ID)
		}
	}
	for _, c := range cmds {
		if _, ok := byID[c.ID]; ok {
			out = append(out, c)
			delete(byID, c.ID)
		}
	}
	return out
}

func nearbyID(cmds []config.Command, i int) string {
	if len(cmds) == 0 {
		return ""
	}
	if i >= len(cmds) {
		return cmds[len(cmds)-1].ID
	}
	return cmds[i].ID
}
