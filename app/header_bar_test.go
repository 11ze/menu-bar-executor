package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// 头部只留应用名：状态和「未保存」都搬走了，别再长回来。
func TestHeaderShowsOnlyAppName(t *testing.T) {
	a := newTestApp(t)
	su := &settingsUI{a: a, pending: true} // pending 为真即「有未保存的修改」
	tt := ui.NewTester(func() { su.headerBar() }, 600, 60)
	defer tt.Close()
	tt.Frame()

	if _, ok := tt.Find("MenuBarExecutor"); !ok {
		t.Fatal("头部没有应用名")
	}
	for _, s := range []string{"未保存", "已保存 10:00:00", "已撤销"} {
		if _, ok := tt.Find(s); ok {
			t.Errorf("头部长出了 %q：结果反馈不该占用标题栏", s)
		}
	}
}

// 红绿灯是原生控件，位置由系统窗口的坐标定；对不齐是自绘头部的事，
// 所以是文字让位给红绿灯，不是反过来。这条钉住结果：文字行的中心落在
// 圆点圆心那条水平线上。
func TestHeaderTextLinesUpWithTrafficLights(t *testing.T) {
	a := newTestApp(t)
	su := &settingsUI{a: a}
	tt := ui.NewTester(func() { su.headerBar() }, 600, 55)
	defer tt.Close()
	tt.Frame()

	r, ok := tt.Find("MenuBarExecutor")
	if !ok {
		t.Fatal("头部没有应用名")
	}
	want := float32(trafficLightTop + trafficLightRadius)
	if got := r.Y + r.H/2; got < want-0.5 || got > want+0.5 {
		t.Errorf("标题行中心 %.2f，红绿灯圆心 %.2f：文字没和红绿灯对齐", got, want)
	}
}
