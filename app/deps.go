package main

import (
	"context"
	"path/filepath"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"

	"menubar-executor/internal/config"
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
	watchSettingsFile        func(ctx context.Context, path string) (events <-chan struct{}, stop func(), err error)
}

func defaultWatchSettingsFile(ctx context.Context, path string) (<-chan struct{}, func(), error) {
	type watchTarget struct {
		dir  string
		base string
	}
	linkDir, linkBase := filepath.Dir(path), filepath.Base(path)
	targets := []watchTarget{{dir: linkDir, base: linkBase}}
	resolved := config.ResolveTarget(path)
	if resDir, resBase := filepath.Dir(resolved), filepath.Base(resolved); resDir != linkDir {
		targets = append(targets, watchTarget{dir: resDir, base: resBase})
	}

	wCtx, wCancel := context.WithCancel(ctx)
	watchers := make([]*mygo.FileWatcher, 0, len(targets))
	for _, t := range targets {
		base := t.base
		w, err := mygo.WatchFiles(wCtx, t.dir, mygo.FileWatchOptions{
			Debounce: 100 * time.Millisecond,
			MaxDelay: 500 * time.Millisecond,
			Ignore: func(p string, isDir bool) bool {
				return isDir || p != base
			},
		})
		if err != nil {
			for _, open := range watchers {
				_ = open.Close()
			}
			wCancel()
			return nil, nil, err
		}
		watchers = append(watchers, w)
	}

	events := make(chan struct{}, 1)
	var wg sync.WaitGroup
	for _, w := range watchers {
		wg.Add(1)
		go func(w *mygo.FileWatcher) {
			defer wg.Done()
			for {
				ev, err := w.Next(wCtx)
				if err != nil {
					wCancel()
					return
				}
				if len(ev) == 0 {
					continue
				}
				select {
				case events <- struct{}{}:
				default:
				}
			}
		}(w)
	}
	go func() {
		wg.Wait()
		close(events)
	}()

	stop := func() {
		wCancel()
		for _, w := range watchers {
			_ = w.Close()
		}
	}
	return events, stop, nil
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
		watchSettingsFile:        defaultWatchSettingsFile,
	}
	bindDefaultUpdater(&d)
	return d
}
