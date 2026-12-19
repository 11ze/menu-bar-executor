package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestPanelSearchFieldClearsQueryKeepingFocus(t *testing.T) {
	a := panelScrollApp(t, 12)
	tt := ui.NewTester(a.view, panelWidth, minHeight)
	defer tt.Close()
	tt.Frame()

	if err := tt.Focus("搜索命令"); err != nil {
		t.Fatal(err)
	}
	a.query.Set("zebra")
	tt.Frame()

	clear, ok := tt.AccessByRole(ui.RoleButton, "Clear")
	if !ok {
		t.Fatalf("搜索框有内容时应显示框架自带的清空按钮，当前文本：%v", tt.Texts())
	}
	tt.ClickAt(clear.Bounds.Center())
	tt.Frame()

	if got := a.query.Get(); got != "" {
		t.Fatalf("点清空后 query = %q，想要空", got)
	}
	if !tt.Focused("搜索命令") {
		t.Fatal("点清空后焦点应留在搜索框")
	}
	if _, ok := tt.Find("item00"); !ok {
		t.Fatal("清空后应重新看到全部命令")
	}
}
