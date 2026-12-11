package main

import (
	"maps"
	"testing"

	"github.com/egoist/mygo/ui"
)

// 行内自执行状态是命令开始执行之后才产生的：面板这时已经挂载好了，
// 状态必须自己出现在对应行上，不能等下一次列表重建，也不能停在“执行中”。
func TestPanelShowsAutoStatusWhenItArrives(t *testing.T) {
	a := panelTestApp(t)
	tt := ui.NewTester(a.view, panelWidth, panelHeight)
	defer tt.Close()
	tt.Frame()

	setAuto := func(st autoState) {
		next := maps.Clone(a.auto.Peek())
		delete(next, "C1")
		if st != (autoState{}) {
			next["C1"] = st
		}
		a.auto.Set(next)
		tt.Frame()
	}

	setAuto(autoState{Loading: true})
	if !hasText(tt, "执行中…") {
		t.Fatalf("挂载后开始的执行没有显示状态行, texts=%v", tt.Texts())
	}

	setAuto(autoState{Text: "已清理 1.2 GB", Full: "已清理 1.2 GB"})
	if !hasText(tt, "已清理 1.2 GB") {
		t.Fatalf("执行结束后状态行停在旧内容, texts=%v", tt.Texts())
	}

	setAuto(autoState{})
	if hasText(tt, "已清理 1.2 GB") || hasText(tt, "执行中…") {
		t.Fatalf("状态清空后状态行还留着, texts=%v", tt.Texts())
	}
}

// hasText 判断画面里是否有这一段文本。
func hasText(tt *ui.Tester, want string) bool {
	for _, x := range tt.Texts() {
		if x == want {
			return true
		}
	}
	return false
}
