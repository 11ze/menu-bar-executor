package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"menubar-executor/internal/config"
	"menubar-executor/internal/library"
	"menubar-executor/internal/runner"
)

func dryRunCard(name string) *commandCard {
	return newCard(&config.Command{ID: "C1", Name: name, Command: "true"})
}

func TestDryRunIgnoresSecondClickWhileRunning(t *testing.T) {
	a := newTestApp(t)
	started := make(chan struct{}, 8)
	a.sys.runCommand = func(runner.Command, func(runner.Outcome)) *runner.Handle {
		started <- struct{}{}
		return nil
	}
	su := &settingsUI{a: a, running: ui.NewSignal(false)}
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

func TestRunButtonShowsRunningState(t *testing.T) {
	running := ui.NewSignal(false)
	a := newTestApp(t)
	su := newSettingsUI(a, library.AllRoute())
	su.running = running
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

func TestDryRunCompletesDialogCopiesAndResetsRunning(t *testing.T) {
	a := newTestApp(t)
	var (
		dialog mygo.MessageOptions
		copied string
		doneCh = make(chan func(runner.Outcome), 1)
	)
	a.sys.runCommand = func(req runner.Command, onDone func(runner.Outcome)) *runner.Handle {
		doneCh <- onDone
		return nil
	}
	a.sys.showMessage = func(opts mygo.MessageOptions) (mygo.MessageResult, error) {
		dialog = opts
		return mygo.MessageResult{Button: 1}, nil
	}
	a.sys.copyToClipboard = func(text string) {
		copied = text
	}

	su := &settingsUI{a: a, running: ui.NewSignal(false)}
	c := dryRunCard("试跑用")
	su.dryRun(c)

	var onDone func(runner.Outcome)
	select {
	case onDone = <-doneCh:
	case <-time.After(2 * time.Second):
		t.Fatal("试跑未调用 runCommand")
	}
	onDone(runner.Outcome{Success: true, ExitCode: 0, Output: "hello world\n"})

	if su.running.Peek() {
		t.Fatal("试跑结束后 running 没复位")
	}
	if dialog.Title != "试跑: 试跑用" || dialog.Message != "退出码 0" || dialog.Detail != "hello world" {
		t.Fatalf("弹窗内容不对: %+v", dialog)
	}
	if copied != "hello world\n" {
		t.Fatalf("点复制输出写入剪贴板 = %q, want %q", copied, "hello world\n")
	}
}
