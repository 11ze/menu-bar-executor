package palette

import (
	"fmt"
	"testing"

	"menubar-executor/internal/config"
)

func benchCommands(n int) []config.Command {
	cmds := make([]config.Command, n)
	for i := range cmds {
		group := []string{"Git", "运维", "开发", "工具"}[i%4]
		cmds[i] = config.Command{
			ID:      fmt.Sprintf("%08X-0000-0000-0000-%012d", i, i),
			Name:    fmt.Sprintf("命令 %d 构建 部署 %d", i, i),
			Command: "echo hi",
			Group:   &group,
		}
	}
	return cmds
}

func BenchmarkDerive26(b *testing.B) {
	cmds := benchCommands(26)
	order := []string{"Git", "运维"}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		Derive(cmds, func(string) bool { return true }, order, GroupVisibility{}, 0)
	}
}

func BenchmarkDerive26Query(b *testing.B) {
	cmds := benchCommands(26)
	order := []string{"Git", "运维"}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		Derive(cmds, func(s string) bool { return len(s) > 3 }, order, GroupVisibility{}, 0)
	}
}

func BenchmarkDerive200(b *testing.B) {
	cmds := benchCommands(200)
	order := []string{"Git", "运维"}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		Derive(cmds, nil, order, GroupVisibility{}, 0)
	}
}
