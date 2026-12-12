package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"menubar-executor/internal/config"
	"menubar-executor/internal/runner"
)

// stubRun 换掉真正跑命令的入口：dryRun 的 goroutine 结束时要更新窗口，
// 测试里没有窗口，真跑会炸。它把每次开跑都发到 channel 上。
func stubRun(t *testing.T) <-chan struct{} {
	t.Helper()
	started := make(chan struct{}, 8)
	old := runCommand
	runCommand = func(runner.Command, func(runner.Outcome)) *runner.Handle {
		started <- struct{}{}
		return nil
	}
	t.Cleanup(func() { runCommand = old })
	return started
}

func dryRunCard(name string) *commandCard {
	return newCard(&config.Command{ID: "C1", Name: name, Command: "true"})
}

// 试跑只留一份进行中的任务：30 秒的命令被连点两次，就会起两个进程、
// 排两个模态弹窗。
func TestDryRunIgnoresSecondClickWhileRunning(t *testing.T) {
	started := stubRun(t)
	su := &settingsUI{a: newTestApp(t), running: ui.NewSignal(false)}
	c := dryRunCard("试跑用")

	su.dryRun(c)
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("第一次点试跑没跑起来")
	}

	if !su.running.Peek() {
		t.Error("跑起来了，按钮却没进进行态")
	}
	su.dryRun(c)
	select {
	case <-started:
		t.Error("连点两次起了第二个进程")
	case <-time.After(50 * time.Millisecond):
	}
}

// 进行态落在按钮上：结果由原生弹窗给出，这段等待不该再占一条 toast。
func TestRunButtonShowsRunningState(t *testing.T) {
	running := ui.NewSignal(false)
	su := &settingsUI{a: newTestApp(t), running: running}
	c := dryRunCard("试跑用")
	tt := ui.NewTester(func() { su.inspectorFor(c) }, 512, 620)
	defer tt.Close()
	tt.Frame()

	if _, ok := tt.Find("试跑"); !ok {
		t.Fatal("平时底栏应该有「试跑」")
	}
	running.Set(true)
	tt.Frame()
	if _, ok := tt.Find("试跑中…"); !ok {
		t.Error("跑起来后按钮没换成进行态文案")
	}
	if _, ok := tt.Find("试跑"); ok {
		t.Error("跑起来后还挂着「试跑」")
	}
}

// 跑完必须把按钮放回来。真正的收尾回调后面跟着原生结果弹窗，测试里弹不出来
// （Dialog.Message 要真实 app），所以单独钉住收尾那一步：它把进行态清掉。
func TestDryRunFinishResetsRunning(t *testing.T) {
	su := &settingsUI{a: newTestApp(t), running: ui.NewSignal(true)}
	su.finishDryRun()
	if su.running.Peek() {
		t.Error("跑完了按钮还在进行态：会一直卡在「试跑中…」")
	}
}
