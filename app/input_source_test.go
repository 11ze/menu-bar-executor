package main

import (
	"slices"
	"testing"
	"time"
)

// stubInputSources 用假的输入法 API 换掉 Carbon TIS：go test 里没有输入法可切，
// 而且这里要断言的是「什么时候切、切到哪个」，不是 TIS 本身。
// 返回的 *[]string 按发生顺序记下 "hide 面板" 与每次切换。
func stubInputSources(t *testing.T, current *string) *[]string {
	t.Helper()
	var log []string
	oldCurrent, oldSelect := inputSourceCurrent, inputSourceSelect
	oldDelay := inputSourceRestoreDelay
	inputSourceCurrent = func() string { return *current }
	inputSourceSelect = func(id string) error {
		log = append(log, "select "+id)
		*current = id
		return nil
	}
	inputSourceRestoreDelay = time.Millisecond
	t.Cleanup(func() {
		inputSourceCurrent, inputSourceSelect = oldCurrent, oldSelect
		inputSourceRestoreDelay = oldDelay
	})
	return &log
}

// waitFor 在 2 秒内轮询 cond：延时路径挂在 time.AfterFunc 上，没法同步断言。
// 轮询的是「回调留下的痕迹」，所以超时返回 false 就代表路径真的没跑。
func waitFor(cond func() bool) bool {
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return true
		}
		time.Sleep(2 * time.Millisecond)
	}
	return cond()
}

// waitLog 等延时恢复那条路径跑完，返回记录快照由调用方比对顺序。
func waitLog(t *testing.T, log *[]string, want int) []string {
	t.Helper()
	waitFor(func() bool { return len(*log) >= want })
	return slices.Clone(*log)
}

// 关面板后才恢复输入法，而且要等窗口真的隐藏再切：面板还占着焦点时切输入源，
// 系统会把切换记在本进程名下，等焦点交回上一个应用时又被它的输入法盖掉，
// 用户看到的就是「关了面板输入法还是面板里那个」。
func TestHideRestoresInputSourceAfterPanelHidden(t *testing.T) {
	current := "com.apple.keylayout.ABC"
	log := stubInputSources(t, &current)
	a := newTestApp(t)
	want := "com.tencent.inputmethod.SCIM"
	a.settings.DefaultInputSource = &want

	a.switchInputSource()
	if got := a.previousInputSource; got != "com.apple.keylayout.ABC" {
		t.Fatalf("呼出时该记住原输入法，got %q", got)
	}

	a.restoreInputSourceAfter(func() { *log = append(*log, "hide 面板") })

	got := waitLog(t, log, 3)
	expect := []string{"select " + want, "hide 面板", "select com.apple.keylayout.ABC"}
	if !slices.Equal(got, expect) {
		t.Fatalf("调用顺序不对\n got: %v\nwant: %v", got, expect)
	}
	if a.previousInputSource != "" {
		t.Fatalf("恢复后该清掉记住的原输入法，got %q", a.previousInputSource)
	}
}

// 延时还没到就把面板又叫出来时不能恢复：那会把刚切好的默认输入法盖回去。
// 原输入法留着，等下一次关面板再恢复。
func TestRestoreSkippedWhenPanelReopened(t *testing.T) {
	current := "com.apple.keylayout.ABC"
	log := stubInputSources(t, &current)
	a := newTestApp(t)
	want := "com.tencent.inputmethod.SCIM"
	a.settings.DefaultInputSource = &want

	a.switchInputSource()
	oldVisible := panelVisible
	panelVisible = func(*app) bool { return true }
	t.Cleanup(func() { panelVisible = oldVisible })

	a.restoreInputSourceAfter(func() {})
	// 等到点回调真的跑完再断言：它会把原输入法补回字段。直接 Sleep 加断言分不清
	// 「守卫生效」和「定时器还没跑到」，那种写法没跑到也算通过。
	if !waitFor(func() bool { return a.previousInputSource != "" }) {
		t.Fatal("延时回调没跑：原输入法没被补回")
	}
	if got := *log; !slices.Equal(got, []string{"select " + want}) {
		t.Fatalf("面板又开着时不该切回输入法，got %v", got)
	}
	if got := a.previousInputSource; got != "com.apple.keylayout.ABC" {
		t.Fatalf("原输入法该留着等下次关闭，got %q", got)
	}
}

// 用户呼出前后用的是同一个输入法时不要白切一次。
func TestSwitchInputSourceSkipsWhenAlreadyDefault(t *testing.T) {
	current := "com.tencent.inputmethod.SCIM"
	log := stubInputSources(t, &current)
	a := newTestApp(t)
	want := "com.tencent.inputmethod.SCIM"
	a.settings.DefaultInputSource = &want

	a.switchInputSource()

	if len(*log) != 0 {
		t.Fatalf("已经是默认输入法，不该切换，got %v", *log)
	}
	if a.previousInputSource != "" {
		t.Fatalf("没切换就不该记原输入法，got %q", a.previousInputSource)
	}
}
