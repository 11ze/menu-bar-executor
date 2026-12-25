package main

import (
	"fmt"
	"maps"
	"testing"

	"github.com/egoist/mygo/ui"

	"menubar-executor/internal/config"
	"menubar-executor/internal/palette"
	"menubar-executor/internal/runner"
)

func TestItemsEqualValueCompareAndAliasFastPath(t *testing.T) {
	g1 := "Git"
	g2 := "Git"
	w1 := "/tmp/a"
	w2 := "/tmp/a"
	c1 := config.Command{ID: "C1", Name: "状态", Command: "git status", Group: &g1, WorkingDirectory: &w1, Notification: true}
	c2 := config.Command{ID: "C1", Name: "状态", Command: "git status", Group: &g2, WorkingDirectory: &w2, Notification: true}
	x := []palette.Item{{Header: "Git"}, {Command: &c1, DisplayIndex: 1}}
	y := []palette.Item{{Header: "Git"}, {Command: &c2, DisplayIndex: 1}}

	if !itemsEqual(x, x) {
		t.Fatal("aliased slice should be equal")
	}
	if !itemsEqual(x, y) {
		t.Fatal("cloned commands with different string pointers should be equal")
	}

	wDiff := "/tmp/b"
	cDiff := c2
	cDiff.WorkingDirectory = &wDiff
	z := []palette.Item{{Header: "Git"}, {Command: &cDiff, DisplayIndex: 1}}
	if itemsEqual(x, z) {
		t.Fatal("different working directory should not be equal")
	}

	zIdx := []palette.Item{{Header: "Git"}, {Command: &c2, DisplayIndex: 2}}
	if itemsEqual(x, zIdx) {
		t.Fatal("different display index should not be equal")
	}

	wantKey := "c:C1|状态|git status|Git|true|false|false|false|1"
	if got := itemKey(x[1]); got != wantKey {
		t.Fatalf("itemKey = %q, want %q", got, wantKey)
	}
}

func TestRunAutoCommandsBatchesInitialLoadingState(t *testing.T) {
	cmds := []config.Command{
		{ID: "A1", Name: "一", Command: "true", AutoExecute: true},
		{ID: "A2", Name: "二", Command: "true", AutoExecute: true},
		{ID: "A3", Name: "三", Command: "true", AutoExecute: true},
	}
	a, _, _ := newPanelControllerApp(t, cmds, nil)
	a.rebuild()
	a.sys.runCommand = func(runner.Command, func(runner.Outcome)) *runner.Handle {
		return &runner.Handle{}
	}

	writes := 0
	tt := ui.NewTester(func() {
		ui.WatchFunc(a.auto.Get, func(cur, _ map[string]autoState) {
			if len(cur) > 0 {
				writes++
			}
		}, maps.Equal)
	}, 100, 100)
	defer tt.Close()
	tt.Frame()

	a.runAutoCommands(1)
	tt.Frame()

	if writes != 1 {
		t.Fatalf("expected 1 batched auto loading update, got %d", writes)
	}
	for _, id := range []string{"A1", "A2", "A3"} {
		if !a.auto.Peek()[id].Loading {
			t.Fatalf("expected %s to be loading", id)
		}
	}
}

func makeBenchPaletteItems(n int) []palette.Item {
	items := make([]palette.Item, 0, n+4)
	for i := range n {
		if i%10 == 0 {
			items = append(items, palette.Item{Header: fmt.Sprintf("Group%d", i/10)})
		}
		g := fmt.Sprintf("Group%d", i/10)
		c := config.Command{
			ID:           fmt.Sprintf("%08X-0000-0000-0000-%012d", i, i),
			Name:         fmt.Sprintf("命令 %d 构建部署", i),
			Command:      "echo hi",
			Group:        &g,
			Notification: true,
		}
		items = append(items, palette.Item{Command: &c, DisplayIndex: i + 1})
	}
	return items
}

func BenchmarkItemKey(b *testing.B) {
	items := makeBenchPaletteItems(20)
	it := items[1]
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = itemKey(it)
	}
}

func BenchmarkItemsEqual50(b *testing.B) {
	x := makeBenchPaletteItems(50)
	y := makeBenchPaletteItems(50)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = itemsEqual(x, y)
	}
}
