package main

import (
	"context"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"menubar-executor/internal/config"
	"menubar-executor/internal/library"
)

func waitForCommandName(t *testing.T, a *app, want string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		var got string
		a.store.View(func(st *config.Settings) {
			if len(st.Commands) > 0 {
				got = st.Commands[0].Name
			}
		})
		if got == want {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	var got string
	a.store.View(func(st *config.Settings) {
		if len(st.Commands) > 0 {
			got = st.Commands[0].Name
		}
	})
	t.Fatalf("command name = %q, want %q", got, want)
}

func TestWatchSettingsReloadsOnEventAndStopsOnCancel(t *testing.T) {
	a, _, _ := newPanelControllerApp(t, []config.Command{diskCmd(idA, "V1")}, nil)
	if err := a.store.Replace(config.Settings{Commands: []config.Command{diskCmd(idA, "V1")}}); err != nil {
		t.Fatal(err)
	}

	evCh := make(chan struct{}, 1)
	stopped := make(chan struct{})
	a.sys.watchSettingsFile = func(ctx context.Context, path string) (<-chan struct{}, func(), error) {
		return evCh, func() {
			select {
			case <-stopped:
			default:
				close(stopped)
			}
		}, nil
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		a.watchSettings(ctx)
	}()

	v2 := config.Settings{Commands: []config.Command{diskCmd(idA, "V2")}}
	if err := config.SaveSettings(a.settingsPath, v2); err != nil {
		t.Fatal(err)
	}
	future := time.Now().Add(2 * time.Second)
	if err := os.Chtimes(a.settingsPath, future, future); err != nil {
		t.Fatal(err)
	}

	evCh <- struct{}{}
	waitForCommandName(t, a, "V2")

	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("watchSettings did not exit after context cancel")
	}
	select {
	case <-stopped:
	default:
		t.Fatal("watchSettings did not call stop function")
	}
}

func TestWatchSettingsCatchesUpOnArmAndRearmsOnSymlinkChange(t *testing.T) {
	a, _, _ := newPanelControllerApp(t, []config.Command{diskCmd(idA, "V1")}, nil)
	if err := a.store.Replace(config.Settings{Commands: []config.Command{diskCmd(idA, "V1")}}); err != nil {
		t.Fatal(err)
	}

	// Simulate write that happened before watcher armed.
	v2 := config.Settings{Commands: []config.Command{diskCmd(idA, "V2")}}
	if err := config.SaveSettings(a.settingsPath, v2); err != nil {
		t.Fatal(err)
	}
	future := time.Now().Add(2 * time.Second)
	if err := os.Chtimes(a.settingsPath, future, future); err != nil {
		t.Fatal(err)
	}

	var enrollCount atomic.Int32
	evCh := make(chan struct{}, 1)
	rearmed := make(chan struct{}, 1)
	a.sys.watchSettingsFile = func(ctx context.Context, path string) (<-chan struct{}, func(), error) {
		n := enrollCount.Add(1)
		if n == 2 {
			select {
			case rearmed <- struct{}{}:
			default:
			}
		}
		return evCh, func() {}, nil
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	go func() {
		defer close(done)
		a.watchSettings(ctx)
	}()

	waitForCommandName(t, a, "V2")

	// Replace settings.json with a symlink pointing to a different target directory.
	extDir := t.TempDir()
	extPath := filepath.Join(extDir, "settings.json")
	v3 := config.Settings{Commands: []config.Command{diskCmd(idA, "V3")}}
	if err := config.SaveSettings(extPath, v3); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(a.settingsPath); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(extPath, a.settingsPath); err != nil {
		t.Fatal(err)
	}
	evCh <- struct{}{}

	select {
	case <-rearmed:
	case <-time.After(2 * time.Second):
		t.Fatal("watchSettings did not re-arm after symlink target change")
	}
	cancel()
	<-done
}

func TestDeferredExternalReloadFlushesWhenLibraryBecomesClean(t *testing.T) {
	a, _, _ := newPanelControllerApp(t, []config.Command{diskCmd(idA, "V1")}, nil)
	if err := a.store.Replace(config.Settings{Commands: []config.Command{diskCmd(idA, "V1")}}); err != nil {
		t.Fatal(err)
	}
	su := newSettingsUI(a, library.AllRoute())
	a.settingsUI = su
	a.sys.settingsWindowVisible = func(*settingsUI) bool { return true }

	su.cards[0].name.Set("本地未保存")
	v2 := config.Settings{Commands: []config.Command{diskCmd(idA, "V2")}}
	if err := config.SaveSettings(a.settingsPath, v2); err != nil {
		t.Fatal(err)
	}
	future := time.Now().Add(2 * time.Second)
	if err := os.Chtimes(a.settingsPath, future, future); err != nil {
		t.Fatal(err)
	}

	a.reloadFromDisk()
	if !a.pendingExternalReload {
		t.Fatal("expected pendingExternalReload to be set when library is dirty")
	}
	if got := su.cards[0].name.Peek(); got != "本地未保存" {
		t.Fatalf("dirty card should not be overwritten: got %q", got)
	}

	su.undoCard(idA)
	if a.pendingExternalReload {
		t.Fatal("expected pendingExternalReload to clear after flushing")
	}
	if got := su.cards[0].name.Peek(); got != "V2" {
		t.Fatalf("expected deferred reload to refresh clean library: got %q, want V2", got)
	}
}

func TestDeferredExternalReloadFlushesOnManualRevertToClean(t *testing.T) {
	a, _, _ := newPanelControllerApp(t, []config.Command{diskCmd(idA, "V1")}, nil)
	if err := a.store.Replace(config.Settings{Commands: []config.Command{diskCmd(idA, "V1")}}); err != nil {
		t.Fatal(err)
	}
	su := newSettingsUI(a, library.AllRoute())
	a.settingsUI = su
	a.sys.settingsWindowVisible = func(*settingsUI) bool { return true }

	tt := ui.NewTester(su.body, 960, 600)
	defer tt.Close()
	tt.Frame()

	su.cards[0].name.Set("临时修改")
	tt.Frame()

	v2 := config.Settings{Commands: []config.Command{diskCmd(idA, "V2")}}
	if err := config.SaveSettings(a.settingsPath, v2); err != nil {
		t.Fatal(err)
	}
	future := time.Now().Add(2 * time.Second)
	if err := os.Chtimes(a.settingsPath, future, future); err != nil {
		t.Fatal(err)
	}
	a.reloadFromDisk()
	if !a.pendingExternalReload {
		t.Fatal("expected pendingExternalReload while dirty")
	}

	// Manually revert field back to original value without clicking undo/save.
	su.cards[0].name.Set("V1")
	tt.Frame()

	if a.pendingExternalReload {
		t.Fatal("expected pendingExternalReload to flush after manual revert to clean")
	}
	if got := su.cards[0].name.Peek(); got != "V2" {
		t.Fatalf("expected library to reload V2 after manual revert, got %q", got)
	}
}
