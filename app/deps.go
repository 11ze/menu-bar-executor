package main

import (
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"

	"menubar-executor/internal/inputsource"
	"menubar-executor/internal/runner"
)

// panelWindow 是面板窗口的窄 seam：生产由 *mygo.Window 满足，测试用内存 fake 满足。
type panelWindow interface {
	Show()
	Focus()
	Hide()
	IsVisible() bool
	Bounds() mygo.Rectangle
	SetSize(w, h int)
	Update(fn func())
}

// sysDeps 集中收口全部跨 OS/框架副作用，消除包级可变测试钩子并保持单测实例隔离。
type sysDeps struct {
	runCommand               func(runner.Command, func(runner.Outcome)) *runner.Handle
	copyToClipboard          func(string)
	showMessage              func(mygo.MessageOptions) (mygo.MessageResult, error)
	openAtLogin              func() bool
	setOpenAtLogin           func(bool) error
	registerGlobalShortcut   func(string, func()) error
	unregisterGlobalShortcut func(string)
	inputSourceCurrent       func() string
	inputSourceSelect        func(string) error
	afterFunc                func(time.Duration, func())
	checkForUpdates          func()
	automaticChecks          func() bool
	setAutomaticChecks       func(bool)
	automaticDownloads       func() bool
	setAutomaticDownloads    func(bool)
	settingsWindowVisible    func(*settingsUI) bool
	showSettingsWindow       func(*settingsUI)
}

func defaultSysDeps() sysDeps {
	d := sysDeps{
		runCommand: runner.Run,
		copyToClipboard: func(text string) {
			_ = mygo.Clipboard.Write(transfer.TextData(text))
		},
		showMessage:              mygo.Dialog.Message,
		openAtLogin:              mygo.App.OpenAtLogin,
		setOpenAtLogin:           mygo.App.SetOpenAtLogin,
		registerGlobalShortcut:   mygo.GlobalShortcut.Register,
		unregisterGlobalShortcut: mygo.GlobalShortcut.Unregister,
		inputSourceCurrent:       inputsource.Current,
		inputSourceSelect:        inputsource.Select,
		afterFunc:                func(d time.Duration, fn func()) { time.AfterFunc(d, fn) },
		settingsWindowVisible:    (*settingsUI).isWindowVisible,
		showSettingsWindow:       (*settingsUI).presentWindow,
	}
	bindDefaultUpdater(&d)
	return d
}
