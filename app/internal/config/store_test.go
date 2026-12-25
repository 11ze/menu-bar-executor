package config

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestStoreOpenMissingAndUpdate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	st := OpenStore(path)
	if st.Err() != nil {
		t.Fatalf("missing file should not error: %v", st.Err())
	}
	if len(st.Current().Commands) != 0 {
		t.Fatalf("expected empty commands, got %d", len(st.Current().Commands))
	}

	got, err := st.Update(func(s *Settings) error {
		s.Commands = append(s.Commands, NewCommand("Echo", "echo hi"))
		s.PaletteResized = true
		return nil
	})
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if !got.PaletteResized || len(got.Commands) != 1 {
		t.Fatalf("returned snapshot mismatch: %+v", got)
	}
	if !st.Current().PaletteResized || len(st.Current().Commands) != 1 {
		t.Fatalf("Current not updated: %+v", st.Current())
	}
	if st.DiskChanged() {
		t.Fatal("DiskChanged should be false right after own Update")
	}

	reloaded := OpenStore(path)
	if reloaded.Err() != nil {
		t.Fatalf("reopen failed: %v", reloaded.Err())
	}
	if !reloaded.Current().PaletteResized || len(reloaded.Current().Commands) != 1 || reloaded.Current().Commands[0].Name != "Echo" {
		t.Fatalf("persisted mismatch: %+v", reloaded.Current())
	}
}

func TestStoreUpdateRollbackOnError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	st := OpenStore(path)
	if _, err := st.Update(func(s *Settings) error {
		s.Commands = []Command{NewCommand("Keep", "echo keep")}
		return nil
	}); err != nil {
		t.Fatalf("seed failed: %v", err)
	}

	wantErr := errors.New("abort")
	_, err := st.Update(func(s *Settings) error {
		s.Commands[0].Name = "Mutated"
		s.GroupOrder = []string{"Dirty"}
		return wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected %v, got %v", wantErr, err)
	}
	cur := st.Current()
	if cur.Commands[0].Name != "Keep" || len(cur.GroupOrder) != 0 {
		t.Fatalf("memory polluted after failed Update: %+v", cur)
	}

	// 磁盘写失败（目录只读）时，即使 Store 健康，内存也不能被污染。
	roDir := t.TempDir()
	roStore := OpenStore(filepath.Join(roDir, "settings.json"))
	if roStore.Err() != nil {
		t.Fatalf("unexpected open error: %v", roStore.Err())
	}
	if err := os.Chmod(roDir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(roDir, 0o755) })
	if _, err := roStore.Update(func(s *Settings) error {
		s.PaletteResized = true
		return nil
	}); err == nil {
		t.Fatal("expected write error for read-only directory")
	}
	if roStore.Current().PaletteResized {
		t.Fatal("memory polluted after disk write failure")
	}
}

func TestStoreProtectsBrokenFileFromOverwrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	const broken = "{ not json"
	if err := os.WriteFile(path, []byte(broken), 0o644); err != nil {
		t.Fatal(err)
	}

	st := OpenStore(path)
	if st.Err() == nil {
		t.Fatal("expected load error for broken JSON")
	}
	if _, err := st.Update(func(s *Settings) error {
		s.UpdatesMigrated = true
		return nil
	}); err == nil {
		t.Fatal("Update must reject writing over broken file")
	}
	if err := st.Replace(Settings{PaletteResized: true}); err == nil {
		t.Fatal("Replace must reject writing over broken file")
	}
	if st.Current().UpdatesMigrated || st.Current().PaletteResized {
		t.Fatal("broken store memory should not be mutated")
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != broken {
		t.Fatalf("broken file was overwritten: %q", raw)
	}
}

func TestStoreHotReloadAndRecovery(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	st := OpenStore(path)
	if err := st.Replace(Settings{Commands: []Command{NewCommand("V1", "echo 1")}}); err != nil {
		t.Fatal(err)
	}
	if st.DiskChanged() {
		t.Fatal("expected DiskChanged=false before external write")
	}

	// 外部写入并显式推进 mtime，避免文件系统秒级/毫秒级时间分辨率碰撞。
	v2 := Settings{Commands: []Command{NewCommand("V2", "echo 2")}}
	if err := SaveSettings(path, v2); err != nil {
		t.Fatal(err)
	}
	future := time.Now().Add(2 * time.Second)
	if err := os.Chtimes(path, future, future); err != nil {
		t.Fatal(err)
	}

	if !st.DiskChanged() {
		t.Fatal("expected DiskChanged=true after external write")
	}
	reloaded, err := st.ReloadIfChanged()
	if err != nil || !reloaded {
		t.Fatalf("ReloadIfChanged = (%v, %v), want (true, nil)", reloaded, err)
	}
	if len(st.Current().Commands) != 1 || st.Current().Commands[0].Name != "V2" {
		t.Fatalf("expected V2 after reload, got %+v", st.Current().Commands)
	}
	if st.DiskChanged() {
		t.Fatal("expected DiskChanged=false after reload")
	}

	// 外部改坏文件：ReloadIfChanged 返回错误、进入保护态，但不反复报变更。
	if err := os.WriteFile(path, []byte("{bad"), 0o644); err != nil {
		t.Fatal(err)
	}
	future2 := future.Add(2 * time.Second)
	if err := os.Chtimes(path, future2, future2); err != nil {
		t.Fatal(err)
	}
	reloaded, err = st.ReloadIfChanged()
	if err == nil || reloaded {
		t.Fatalf("expected reload error on broken file, got (%v, %v)", reloaded, err)
	}
	if st.Err() == nil {
		t.Fatal("expected Err() != nil after broken reload")
	}
	if st.DiskChanged() {
		t.Fatal("broken file mtime should be recorded to avoid busy loop")
	}

	// 外部修复文件后再次重载恢复正常。
	v3 := Settings{Commands: []Command{NewCommand("V3", "echo 3")}}
	if err := SaveSettings(path, v3); err != nil {
		t.Fatal(err)
	}
	future3 := future2.Add(2 * time.Second)
	if err := os.Chtimes(path, future3, future3); err != nil {
		t.Fatal(err)
	}
	reloaded, err = st.ReloadIfChanged()
	if err != nil || !reloaded || st.Err() != nil {
		t.Fatalf("expected recovery, got reloaded=%v err=%v storeErr=%v", reloaded, err, st.Err())
	}
	if st.Current().Commands[0].Name != "V3" {
		t.Fatalf("expected V3 after recovery, got %+v", st.Current().Commands)
	}
}

func TestStoreCurrentReturnsDeepCopy(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	st := OpenStore(path)
	group := "Ops"
	if err := st.Replace(Settings{
		Commands:   []Command{{ID: NewUUID(), Name: "A", Command: "echo a", Group: &group}},
		GroupOrder: []string{"Ops"},
	}); err != nil {
		t.Fatal(err)
	}

	snap := st.Current()
	snap.Commands[0].Name = "Hacked"
	*snap.Commands[0].Group = "HackedGroup"
	snap.GroupOrder[0] = "HackedOrder"

	fresh := st.Current()
	if fresh.Commands[0].Name != "A" || *fresh.Commands[0].Group != "Ops" || fresh.GroupOrder[0] != "Ops" {
		t.Fatalf("Store state mutated via returned snapshot: %+v", fresh)
	}
}

func TestStoreViewLockFreeAndTracksUpdates(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	st := OpenStore(path)
	var seen int
	st.View(func(s *Settings) {
		seen = len(s.Commands)
	})
	if seen != 0 {
		t.Fatalf("expected 0 commands, got %d", seen)
	}

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 50; i++ {
			_, _ = st.Update(func(s *Settings) error {
				s.Commands = append(s.Commands, NewCommand("Cmd", "echo hi"))
				return nil
			})
		}
	}()
	go func() {
		defer wg.Done()
		prev := 0
		for i := 0; i < 500; i++ {
			st.View(func(s *Settings) {
				if len(s.Commands) < prev {
					t.Errorf("command count went backwards: %d < %d", len(s.Commands), prev)
				}
				prev = len(s.Commands)
			})
		}
	}()
	wg.Wait()

	var final int
	st.View(func(s *Settings) {
		final = len(s.Commands)
	})
	if final != 50 {
		t.Fatalf("expected 50 commands, got %d", final)
	}
}

func BenchmarkStoreView(b *testing.B) {
	st := NewStore(filepath.Join(b.TempDir(), "settings.json"), Settings{
		Commands: make([]Command, 26),
	})
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		st.View(func(s *Settings) {
			_ = len(s.Commands)
		})
	}
}

func BenchmarkStoreCurrent(b *testing.B) {
	st := NewStore(filepath.Join(b.TempDir(), "settings.json"), Settings{
		Commands: make([]Command, 26),
	})
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s := st.Current()
		_ = len(s.Commands)
	}
}
