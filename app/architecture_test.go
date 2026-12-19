package main

// 架构不变量：进程执行的唯一出口是 internal/runner。
//
// 这条检查来自已删除的 Swift 版 scripts/lint.sh 第 2 条
// （Process execution goes solely through CommandExecutor -> ProcessRunner）。
//
// 两道闸：
//  1. 任何 app/ 下（除 internal/runner）的文件都不许 import "os/exec"——按 import 判，
//     所以别名 import（ex "os/exec"）也躲不过。
//  2. 源码扫一遍启动进程的调用，每一处都必须被 execAllowlist 里登记的 marker 命中。
//
// shortcut.go 有一处历史迁移用的只读读取（默认快捷键），登记在下面并写明理由。

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// execAllowance 是一个被豁免的文件：它 import 了 os/exec，且只允许出现 markers 里的调用。
type execAllowance struct {
	file    string   // 相对 app/ 的路径
	markers []string // 每处调用必须包含其中之一，避免整文件豁免
	reason  string
}

var execAllowlist = []execAllowance{
	{
		file:    "shortcut.go",
		markers: []string{`exec.Command("defaults", "read"`},
		reason:  "读取旧版 com.cai.menu-bar-executor 的快捷键设置，只读迁移用，不执行用户命令",
	},
}

// processStarters 是起进程的所有写法；新增写法要先想清楚是不是又开了个出口。
var processStarters = []string{
	"exec.Command(",
	"exec.CommandContext(",
	"os.StartProcess(",
	"syscall.Exec(",
	"syscall.ForkExec(",
	"syscall.StartProcess(",
}

// allowanceFor 返回豁免登记（如果有）。
func allowanceFor(file string) (execAllowance, bool) {
	for _, a := range execAllowlist {
		if a.file == file {
			return a, true
		}
	}
	return execAllowance{}, false
}

// importsExec 判断该文件是否 import 了 os/exec（别名也认）。
func importsExec(t *testing.T, path string) bool {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
	if err != nil {
		t.Fatalf("%s 解析失败：%v", path, err)
	}
	for _, spec := range f.Imports {
		if spec.Path.Value == `"os/exec"` {
			return true
		}
	}
	return false
}

// TestProcessExecutionHasSingleSeam 扫源码，禁止 internal/runner 之外起进程。
func TestProcessExecutionHasSingleSeam(t *testing.T) {
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err // 读不到目录就让检查失败，别静默跳过——跳过等于护栏失效
		}
		if d.IsDir() {
			return nil
		}
		// 只看产品代码：测试文件里出现这些字样的是检查本身。
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		slash := filepath.ToSlash(path)
		if strings.HasPrefix(slash, "internal/runner/") {
			return nil
		}
		allowance, allowed := allowanceFor(slash)
		if importsExec(t, path) && !allowed {
			t.Errorf("%s import 了 os/exec；把它移进 internal/runner，或在 execAllowlist 登记理由", slash)
		}
		raw, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		for i, line := range strings.Split(string(raw), "\n") {
			for _, starter := range processStarters {
				if !strings.Contains(line, starter) {
					continue
				}
				if allowed && matchesMarker(line, allowance.markers) {
					break
				}
				t.Errorf("%s:%d 起进程（%s）；把它移进 internal/runner，或在 execAllowlist 登记理由",
					slash, i+1, strings.TrimSpace(line))
				break
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func matchesMarker(line string, markers []string) bool {
	for _, m := range markers {
		if strings.Contains(line, m) {
			return true
		}
	}
	return false
}

// TestExecAllowlistStaysHonest 保证登记表没有腐烂：豁免的文件必须真的存在、
// 真的还 import 着 os/exec。删了那处调用却留着登记，护栏就变成摆设。
func TestExecAllowlistStaysHonest(t *testing.T) {
	for _, a := range execAllowlist {
		if _, err := os.Stat(a.file); err != nil {
			t.Errorf("execAllowlist 里的 %s 不存在：%v", a.file, err)
			continue
		}
		if !importsExec(t, a.file) {
			t.Errorf("execAllowlist 里的 %s 已经不再 import os/exec，删掉这条登记", a.file)
		}
		if len(a.markers) == 0 {
			t.Errorf("execAllowlist 里的 %s 没有 marker，等于整文件豁免", a.file)
		}
		if strings.TrimSpace(a.reason) == "" {
			t.Errorf("execAllowlist 里的 %s 没写理由", a.file)
		}
	}
}
