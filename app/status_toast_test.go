package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 结果反馈的寿命是这个方案的核心承诺：
// 成功/提示 4 秒后自己走，失败留在原地等用户处理，并且能一键复制详情。
func TestNotifyExpiresOnItsOwn(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Button("保存").OnClick(func() { notify("已保存 10:00:00") })
	}, 400, 200)
	defer tt.Close()
	tt.Frame()

	if err := tt.Click("保存"); err != nil {
		t.Fatalf("点保存: %v", err)
	}
	tt.Frame()
	if _, ok := tt.Find("已保存 10:00:00"); !ok {
		t.Fatal("保存后没有出现提示")
	}

	tt.Advance(5 * time.Second)
	tt.Frame()
	if _, ok := tt.Find("已保存 10:00:00"); ok {
		t.Error("成功提示 5 秒后还在：它应该自己走")
	}
}

func TestNotifyFailStaysUntilDismissed(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Button("保存").OnClick(func() { notifyFail("保存失败", "permission denied") })
	}, 400, 200)
	tt.Frame()

	if err := tt.Click("保存"); err != nil {
		t.Fatalf("点保存: %v", err)
	}
	tt.Frame()
	if _, ok := tt.Find("保存失败"); !ok {
		t.Fatal("保存失败后没有出现提示")
	}

	tt.Advance(5 * time.Minute)
	tt.Frame()
	if _, ok := tt.Find("保存失败"); !ok {
		t.Error("失败提示自己消失了：它应该留到用户处理")
	}
	if _, ok := tt.Find("复制详情"); !ok {
		t.Error("失败提示没有复制详情的按钮")
	}
}

// 业务函数也会在没有窗口的场合被调用（单测直接调 prefsChanged、commit 这类）。
// 那时没有窗口能显示提示，不该因为提示而 panic。
func TestNotifyWithoutWindowIsIgnored(t *testing.T) {
	notify("已保存 10:00:00")
	notifyFail("保存失败", "permission denied")
}

// 失败提示不自己消失，就必须有能关掉它的东西：框架的 toast 行只给
// Action 按钮画按钮、给它 Esc，所以不带详情的失败也得挂一个。
func TestNotifyFailWithoutDetailCanBeClosed(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Button("重命名").OnClick(func() { notifyFail("分组已存在：dev", "") })
	}, 400, 200)
	defer tt.Close()
	tt.Frame()

	if err := tt.Click("重命名"); err != nil {
		t.Fatalf("点重命名: %v", err)
	}
	tt.Frame()
	if _, ok := tt.Find("分组已存在：dev"); !ok {
		t.Fatal("重名后没有提示")
	}
	if err := tt.Click("关闭"); err != nil {
		t.Fatalf("关不掉：%v", err)
	}
	tt.Frame()
	if _, ok := tt.Find("分组已存在：dev"); ok {
		t.Error("点了关闭还在：失败提示必须能关掉")
	}
}

// 同一类失败连着来，只留最新一条，不要让常驻提示堆起来。
func TestNotifyFailReplacesSameKind(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Button("保存").OnClick(func() {
			notifyFail("保存失败", "第一次")
			notifyFail("保存失败", "第二次")
		})
	}, 400, 200)
	defer tt.Close()
	tt.Frame()

	if err := tt.Click("保存"); err != nil {
		t.Fatalf("点保存: %v", err)
	}
	tt.Frame()
	if _, ok := tt.Find("第一次"); ok {
		t.Error("旧的那条还在：同类失败应该被新的覆盖")
	}
	if _, ok := tt.Find("第二次"); !ok {
		t.Error("没有最新的那条")
	}
}
