package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo"
)

func readStates(t *testing.T, s *windowStates) map[string]mygo.WindowState {
	t.Helper()
	loaded, err := newWindowStates(s.path).LoadWindowStates()
	if err != nil {
		t.Fatalf("载入 %s: %v", s.path, err)
	}
	return loaded
}

func TestWindowStatesEmptyWithoutFile(t *testing.T) {
	s := newWindowStates(filepath.Join(t.TempDir(), "window-state.json"))
	states, err := s.LoadWindowStates()
	if err != nil {
		t.Fatalf("没有文件应视为没有记录，报错: %v", err)
	}
	if len(states) != 0 {
		t.Fatalf("应没有记录，得到 %v", states)
	}
}

// 面板只是隐藏，不会关闭；remember 必须当场落盘。
func TestWindowStatesRememberWritesImmediately(t *testing.T) {
	s := newWindowStates(filepath.Join(t.TempDir(), "nested", "window-state.json"))
	if err := s.remember(paletteStateKey, mygo.Rectangle{X: 120, Y: 240, Width: 640, Height: 300}); err != nil {
		t.Fatalf("remember: %v", err)
	}
	got, ok := readStates(t, s)[paletteStateKey]
	if !ok {
		t.Fatal("文件里没有 palette 记录")
	}
	if want := (mygo.WindowState{X: 120, Y: 240, Width: 640, Height: 300}); got != want {
		t.Fatalf("记录 %+v，want %+v", got, want)
	}
}

// 几何没变就不重写文件，免得每次关面板都写一次盘。
func TestWindowStatesRememberSkipsUnchanged(t *testing.T) {
	path := filepath.Join(t.TempDir(), "window-state.json")
	s := newWindowStates(path)
	if err := s.remember(paletteStateKey, mygo.Rectangle{X: 1, Y: 2, Width: 640, Height: 300}); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.remember(paletteStateKey, mygo.Rectangle{X: 1, Y: 2, Width: 640, Height: 300}); err != nil {
		t.Fatal(err)
	}
	again, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if !again.ModTime().Equal(info.ModTime()) {
		t.Fatal("几何没变却重写了文件")
	}
}

// 框架自己也会把当前几何记进 states（只在窗口关闭、应用退出时才写盘），
// 所以关面板那一刻文件可能还不存在。remember 若拿 states 比"有没有变"，
// 会误判成已经存过而跳过写盘——面板位置就丢了。
func TestWindowStatesRememberWritesWhileFrameworkStateInMemory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "window-state.json")
	s := newWindowStates(path)
	if _, err := s.LoadWindowStates(); err != nil {
		t.Fatal(err)
	}
	want := mygo.WindowState{X: 960, Y: 274, Width: 640, Height: 250}
	// 框架把面板当前几何记进共享的 map，但还没有写盘。
	s.states[paletteStateKey] = want
	if err := s.remember(paletteStateKey, mygo.Rectangle{X: 960, Y: 274, Width: 640, Height: 250}); err != nil {
		t.Fatalf("remember: %v", err)
	}
	got, ok := readStates(t, s)[paletteStateKey]
	if !ok {
		t.Fatal("文件里没有 palette 记录：关面板时没落盘")
	}
	if got != want {
		t.Fatalf("记录 %+v，want %+v", got, want)
	}
}

// 框架保存其它窗口的几何时，不能把 remember 记下的面板位置丢掉。
func TestWindowStatesSaveKeepsOtherKeys(t *testing.T) {
	s := newWindowStates(filepath.Join(t.TempDir(), "window-state.json"))
	if err := s.remember(paletteStateKey, mygo.Rectangle{X: 5, Y: 6, Width: 640, Height: 300}); err != nil {
		t.Fatal(err)
	}
	states := readStates(t, s)
	states[libraryStateKey] = mygo.WindowState{X: 10, Y: 20, Width: 1080, Height: 720}
	if err := s.SaveWindowStates(states); err != nil {
		t.Fatalf("SaveWindowStates: %v", err)
	}
	got := readStates(t, s)
	if _, ok := got[paletteStateKey]; !ok {
		t.Fatal("保存命令库几何后丢了面板位置")
	}
	if got[libraryStateKey].Width != 1080 {
		t.Fatalf("命令库几何 %+v", got[libraryStateKey])
	}
}

// 坏文件当作没有记录，不能让它挡住启动。
func TestWindowStatesIgnoreCorruptFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "window-state.json")
	if err := os.WriteFile(path, []byte("{不是 json"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := newWindowStates(path)
	if _, err := s.LoadWindowStates(); err == nil {
		t.Fatal("坏文件应报错，由调用方回退默认几何")
	}
}

// 框架保存时会用自己那张 map 换掉 store 里的，remember 之后的新值不能被它冲掉：
// 先关过命令库窗口（触发一次框架保存），再移动面板并隐藏，退出时框架又保存一遍
// （它那张 map 里没有面板新位置），panel 位置就丢了。
func TestWindowStatesFrameworkSaveKeepsRemembered(t *testing.T) {
	path := filepath.Join(t.TempDir(), "window-state.json")
	s := newWindowStates(path)
	shared, err := s.LoadWindowStates() // 框架持有的就是这张 map
	if err != nil {
		t.Fatal(err)
	}
	shared[libraryStateKey] = mygo.WindowState{X: 10, Y: 20, Width: 1080, Height: 720}
	if err := s.SaveWindowStates(map[string]mygo.WindowState{
		libraryStateKey: shared[libraryStateKey],
	}); err != nil {
		t.Fatalf("命令库窗口关闭时的保存: %v", err)
	}
	// 用户移动面板后隐藏：remember 当场落盘。
	want := mygo.WindowState{X: 300, Y: 160, Width: 640, Height: 250}
	if err := s.remember(paletteStateKey, mygo.Rectangle{X: 300, Y: 160, Width: 640, Height: 250}); err != nil {
		t.Fatalf("remember: %v", err)
	}
	// 退出时框架再保存一次，它只知道命令库那张窗口。
	if err := s.SaveWindowStates(map[string]mygo.WindowState{
		libraryStateKey: shared[libraryStateKey],
	}); err != nil {
		t.Fatalf("退出时的保存: %v", err)
	}
	got, ok := readStates(t, s)[paletteStateKey]
	if !ok {
		t.Fatal("退出时的保存把面板位置冲掉了")
	}
	if got != want {
		t.Fatalf("面板记录 %+v，want %+v", got, want)
	}
}

// 框架的 map 里也可能是旧值（移动后 300ms 内就隐藏，它来不及捕获），
// 这种时候以 remember 记下的为准。
func TestWindowStatesRememberedBeatsStaleFrameworkState(t *testing.T) {
	path := filepath.Join(t.TempDir(), "window-state.json")
	stale := mygo.WindowState{X: 960, Y: 274, Width: 640, Height: 250}
	raw, err := json.Marshal(map[string]mygo.WindowState{paletteStateKey: stale})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	s := newWindowStates(path)
	if _, err := s.LoadWindowStates(); err != nil {
		t.Fatal(err)
	}
	want := mygo.WindowState{X: 300, Y: 160, Width: 640, Height: 250}
	if err := s.remember(paletteStateKey, mygo.Rectangle{X: 300, Y: 160, Width: 640, Height: 250}); err != nil {
		t.Fatalf("remember: %v", err)
	}
	if err := s.SaveWindowStates(map[string]mygo.WindowState{paletteStateKey: stale}); err != nil {
		t.Fatalf("SaveWindowStates: %v", err)
	}
	if got := readStates(t, s)[paletteStateKey]; got != want {
		t.Fatalf("面板记录 %+v，want %+v（旧值盖掉了新值）", got, want)
	}
}

// ClearWindowStates 传空 map：那是清空语义，不能把旧记录合并回来。
func TestWindowStatesSaveEmptyClears(t *testing.T) {
	path := filepath.Join(t.TempDir(), "window-state.json")
	s := newWindowStates(path)
	if err := s.remember(paletteStateKey, mygo.Rectangle{X: 1, Y: 2, Width: 640, Height: 300}); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveWindowStates(map[string]mygo.WindowState{}); err != nil {
		t.Fatalf("SaveWindowStates: %v", err)
	}
	if got := readStates(t, s); len(got) != 0 {
		t.Fatalf("空 map 应清空，得到 %v", got)
	}
}
