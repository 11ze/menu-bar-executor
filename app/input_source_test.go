package main

import (
	"slices"
	"testing"

	"menubar-executor/internal/config"
)

func stubInputSources(a *app, current *string) *[]string {
	var log []string
	a.sys.inputSourceCurrent = func() string { return *current }
	a.sys.inputSourceSelect = func(id string) error {
		log = append(log, "select "+id)
		*current = id
		return nil
	}
	return &log
}

func TestHideRestoresInputSourceAfterPanelHidden(t *testing.T) {
	current := "com.apple.keylayout.ABC"
	want := "com.tencent.inputmethod.SCIM"
	a, win, clk := newPanelControllerApp(t, nil, nil)
	seedTestSettings(a, config.Settings{DefaultInputSource: &want})
	log := stubInputSources(a, &current)

	a.show()
	clk.tasks = nil
	if got := a.previousInputSource; got != "com.apple.keylayout.ABC" {
		t.Fatalf("呼出时该记住原输入法，got %q", got)
	}

	a.hide()
	if win.visible {
		t.Fatal("hide 后窗口应已隐藏")
	}
	if slices.Contains(*log, "select com.apple.keylayout.ABC") {
		t.Fatalf("延时到达前不应提前恢复输入法，got %v", *log)
	}

	clk.flushAll()
	expect := []string{"select " + want, "select com.apple.keylayout.ABC"}
	if !slices.Equal(*log, expect) {
		t.Fatalf("调用顺序不对\n got: %v\nwant: %v", *log, expect)
	}
	if a.previousInputSource != "" {
		t.Fatalf("恢复后该清掉记住的原输入法，got %q", a.previousInputSource)
	}
}

func TestRestoreSkippedWhenPanelReopened(t *testing.T) {
	current := "com.apple.keylayout.ABC"
	want := "com.tencent.inputmethod.SCIM"
	a, win, clk := newPanelControllerApp(t, nil, nil)
	seedTestSettings(a, config.Settings{DefaultInputSource: &want})
	log := stubInputSources(a, &current)

	a.show()
	clk.tasks = nil
	a.hide()

	// 延时恢复还没触发前，面板又被呼出。
	win.visible = true
	clk.flushAll()

	if got := *log; !slices.Equal(got, []string{"select " + want}) {
		t.Fatalf("面板又开着时不该切回输入法，got %v", got)
	}
	if got := a.previousInputSource; got != "com.apple.keylayout.ABC" {
		t.Fatalf("原输入法该留着等下次关闭，got %q", got)
	}
}

func TestSwitchInputSourceSkipsWhenAlreadyDefault(t *testing.T) {
	current := "com.tencent.inputmethod.SCIM"
	want := "com.tencent.inputmethod.SCIM"
	a := newTestApp(t)
	seedTestSettings(a, config.Settings{DefaultInputSource: &want})
	log := stubInputSources(a, &current)

	a.switchInputSource()

	if len(*log) != 0 {
		t.Fatalf("已经是默认输入法，不该切换，got %v", *log)
	}
	if a.previousInputSource != "" {
		t.Fatalf("没切换就不该记原输入法，got %q", a.previousInputSource)
	}
}
