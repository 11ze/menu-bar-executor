// 窗口几何（位置+尺寸）的存储。恢复交给 mygo 的 WindowOptions.StateKey，
// 落盘交给这里的 WindowStateStore：代替 mygo 默认的
// ~/Library/Application Support/<app>/window-state.json，跟其它配置放同一
// 目录，MBE_CONFIG_DIR 就能一并隔离。
package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
)

// 窗口几何在 window-state.json 里的 key。
const (
	paletteStateKey = "palette"
	libraryStateKey = "library"
)

// windowStates 是 mygo 的 WindowStateStore。框架创建带 StateKey 的窗口时
// 调一次 LoadWindowStates，窗口关闭与应用退出时调 SaveWindowStates。
// 面板只是隐藏、不会关闭，所以另给 remember：隐藏面板时就立刻落盘，
// 强杀或崩溃也不会丢位置。
type windowStates struct {
	path   string
	states map[string]mygo.WindowState
	// saved 是上次真正写进文件的内容。remember 只能拿它比对：框架自己也会
	// 把各窗口的当前几何记进 states，但只在窗口关闭、应用退出时才写盘，关面板
	// 那一刻文件可能还不存在。拿 states 比对会把这种情况误判成"已经存过"，
	// 于是跳过写盘，面板位置就丢了。
	saved map[string]mygo.WindowState
	// pending 是 remember 记下、但还没被框架那次保存确认过的几何。框架保存时
	// 传进来的是它自己那张 map（窗口关闭时捕获的），里面的值可能比 remember 旧
	// （移动后 300ms 内就隐藏，它来不及捕获），甚至根本没有这个 key（面板只隐藏
	// 不关闭，它只在退出时才保存）。合并时这些 key 以 pending 为准。
	pending map[string]mygo.WindowState
}

func newWindowStates(path string) *windowStates {
	return &windowStates{
		path:    path,
		states:  map[string]mygo.WindowState{},
		saved:   map[string]mygo.WindowState{},
		pending: map[string]mygo.WindowState{},
	}
}

// LoadWindowStates 读回上次记下的几何。文件不存在或坏了都当作没有记录：
// 框架会退回窗口自己的默认几何，下次保存覆盖掉坏文件。
func (s *windowStates) LoadWindowStates() (map[string]mygo.WindowState, error) {
	raw, err := os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return s.states, nil
	} else if err != nil {
		return nil, err
	}
	var states map[string]mygo.WindowState
	if err := json.Unmarshal(raw, &states); err != nil {
		return nil, err
	}
	if states != nil {
		s.states = states
		// 文件里的内容就是已落盘的内容。
		s.saved = copyStates(states)
	}
	return s.states, nil
}

// SaveWindowStates 合并框架交来的几何并写盘。框架传的是它自己那张 map，
// 里面缺的（面板只隐藏不关闭）或过期的（来不及捕获）以 pending 为准；
// 空 map 是 ClearWindowStates 的清空语义，直接覆盖，不能合并回来。
func (s *windowStates) SaveWindowStates(states map[string]mygo.WindowState) error {
	if len(states) == 0 {
		s.states = map[string]mygo.WindowState{}
		s.pending = map[string]mygo.WindowState{}
		return s.save()
	}
	merged := copyStates(s.states)
	for key, state := range states {
		if _, remembered := s.pending[key]; remembered {
			continue
		}
		merged[key] = state
	}
	s.states = merged
	s.pending = map[string]mygo.WindowState{}
	return s.save()
}

// remember 记下某个窗口当前的几何并立刻写盘。只写位置和尺寸（面板不会被
// 最大化），像素字段留空，免得旧值在换算不同缩放的屏幕时盖掉这里。
func (s *windowStates) remember(key string, b mygo.Rectangle) error {
	if b.Width <= 0 || b.Height <= 0 {
		return nil
	}
	next := mygo.WindowState{X: b.X, Y: b.Y, Width: b.Width, Height: b.Height}
	if prev, ok := s.saved[key]; ok && prev == next {
		return nil
	}
	s.states[key] = next
	s.pending[key] = next
	return s.save()
}

// save 原子写：先写 .tmp 再改名，中途失败不会留下半个文件。
func (s *windowStates) save() error {
	raw, err := json.MarshalIndent(s.states, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, append(raw, '\n'), 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, s.path); err != nil {
		return err
	}
	s.saved = copyStates(s.states)
	return nil
}

func copyStates(states map[string]mygo.WindowState) map[string]mygo.WindowState {
	out := make(map[string]mygo.WindowState, len(states))
	for k, v := range states {
		out[k] = v
	}
	return out
}
