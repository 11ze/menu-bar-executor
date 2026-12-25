package config

import (
	"errors"
	"os"
	"sync"
	"sync/atomic"
)

var ErrBrokenSettings = errors.New("配置文件无法解析，已停止写回以保护原文件")

type Store struct {
	mu      sync.Mutex
	path    string
	current Settings
	snap    atomic.Pointer[Settings]
	loadErr error
	modNano int64
}

func OpenStore(path string) *Store {
	s := &Store{path: path}
	s.reloadLocked()
	return s
}

func NewStore(path string, initial Settings) *Store {
	s := &Store{
		path:    path,
		current: CloneSettings(initial),
	}
	s.storeSnapLocked()
	s.recordModLocked()
	return s
}

func (s *Store) Current() Settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	return CloneSettings(s.current)
}

// View 借用只读快照避免深拷贝，调用方不得修改传入的 Settings。
func (s *Store) View(fn func(*Settings)) {
	fn(s.snap.Load())
}

func (s *Store) Err() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.loadErr
}

func (s *Store) DiskChanged() bool {
	info, err := os.Stat(s.path)
	if err != nil {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.modNano != info.ModTime().UnixNano()
}

func (s *Store) Reload() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reloadLocked()
	return s.loadErr
}

func (s *Store) ReloadIfChanged() (bool, error) {
	info, err := os.Stat(s.path)
	if err != nil {
		return false, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.modNano == info.ModTime().UnixNano() {
		return false, nil
	}
	s.reloadLocked()
	if s.loadErr != nil {
		return false, s.loadErr
	}
	return true, nil
}

func (s *Store) Update(fn func(*Settings) error) (Settings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.loadErr != nil {
		return Settings{}, ErrBrokenSettings
	}
	next := CloneSettings(s.current)
	if err := fn(&next); err != nil {
		return Settings{}, err
	}
	if err := s.commitLocked(next); err != nil {
		return Settings{}, err
	}
	return CloneSettings(s.current), nil
}

func (s *Store) Replace(next Settings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.loadErr != nil {
		return ErrBrokenSettings
	}
	return s.commitLocked(CloneSettings(next))
}

func (s *Store) reloadLocked() {
	loaded, err := LoadSettings(s.path)
	if err != nil {
		s.current = DefaultSettings()
		s.loadErr = err
	} else {
		s.current = loaded
		s.loadErr = nil
	}
	s.storeSnapLocked()
	s.recordModLocked()
}

func (s *Store) commitLocked(next Settings) error {
	if err := SaveSettings(s.path, next); err != nil {
		return err
	}
	s.current = next
	s.storeSnapLocked()
	s.recordModLocked()
	return nil
}

func (s *Store) storeSnapLocked() {
	cloned := CloneSettings(s.current)
	s.snap.Store(&cloned)
}

func (s *Store) recordModLocked() {
	if info, err := os.Stat(s.path); err == nil {
		s.modNano = info.ModTime().UnixNano()
	}
}

func CloneCommand(c Command) Command {
	if c.WorkingDirectory != nil {
		v := *c.WorkingDirectory
		c.WorkingDirectory = &v
	}
	if c.Group != nil {
		v := *c.Group
		c.Group = &v
	}
	return c
}

func CloneCommands(src []Command) []Command {
	if src == nil {
		return nil
	}
	out := make([]Command, len(src))
	for i, c := range src {
		out[i] = CloneCommand(c)
	}
	return out
}

func CloneSettings(s Settings) Settings {
	out := s
	out.Commands = CloneCommands(s.Commands)
	if s.DefaultInputSource != nil {
		v := *s.DefaultInputSource
		out.DefaultInputSource = &v
	}
	if s.GroupOrder != nil {
		out.GroupOrder = append([]string(nil), s.GroupOrder...)
	}
	if s.HiddenGroups != nil {
		out.HiddenGroups = append([]string(nil), s.HiddenGroups...)
	}
	if s.legacyAutoCheck != nil {
		v := *s.legacyAutoCheck
		out.legacyAutoCheck = &v
	}
	return out
}
