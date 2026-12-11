package main

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 搜索框有内容时出现清空按钮：点它清空搜索，焦点留在输入框里继续输入；
// 清空后按钮自己隐藏。
func TestSearchClearButtonClearsQueryAndKeepsFocus(t *testing.T) {
	q := ui.NewSignal("git")
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Of(style.Padding(20))).Children(func() {
			in := ui.TextInput(q)
			in.Label("搜索")
			in.Children(func() { searchClear(q) })
		})
	}, 320, 120)
	defer tt.Close()
	tt.Frame()

	if err := tt.Focus("搜索"); err != nil {
		t.Fatal(err)
	}
	clear, ok := tt.AccessByRole(ui.RoleButton, "清空搜索")
	if !ok {
		t.Fatalf("有内容时应显示清空按钮，当前文本：%v", tt.Texts())
	}
	tt.ClickAt(clear.Bounds.Center())
	if got := q.Get(); got != "" {
		t.Fatalf("点清空后 query = %q，想要空", got)
	}
	if !tt.Focused("搜索") {
		t.Fatal("点清空后焦点应留在搜索框")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "清空搜索"); ok {
		t.Fatal("清空后清空按钮应隐藏")
	}
}
