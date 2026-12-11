package main

import (
	"testing"

	"menubar-executor/internal/history"
)

// commandForRecord 是历史详情「重新执行」的执行参数来源：工作目录与
// 「直接执行」标记必须一起带过去，否则重跑的命令换了 cwd、也换了执行路径，
// 结果和第一次对不上。
func TestCommandForRecordKeepsReplayFields(t *testing.T) {
	rec := history.Record{
		ID:               "R1",
		CommandName:      "构建",
		CommandText:      "mygo build",
		WorkingDirectory: "/tmp/x",
		DirectExecution:  true,
	}
	cmd := commandForRecord(rec)
	if cmd.ID != "R1" || cmd.Name != "构建" || cmd.Command != "mygo build" || !cmd.DirectExecution {
		t.Fatalf("%+v", cmd)
	}
	if cmd.WorkingDirectory == nil || *cmd.WorkingDirectory != "/tmp/x" {
		t.Fatalf("工作目录丢失: %+v", cmd.WorkingDirectory)
	}

	// 旧版记录没有这两项：保持空目录 + 走交互式 shell，与旧版行为一致。
	legacy := commandForRecord(history.Record{CommandName: "旧", CommandText: "true"})
	if legacy.WorkingDirectory != nil || legacy.DirectExecution {
		t.Fatalf("legacy %+v", legacy)
	}
}
