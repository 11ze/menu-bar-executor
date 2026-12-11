//go:build !darwin

package inputsource

import "errors"

func Current() string     { return "" }
func Select(string) error { return errors.New("仅支持 macOS") }
func Available() []string { return nil }

// Source 与 darwin 实现同形，供非 darwin 构建的调用方编译。
type Source struct {
	ID   string
	Name string
}

// Sources 与 darwin 实现保持同一接口，返回空列表。
func Sources() []Source { return nil }
