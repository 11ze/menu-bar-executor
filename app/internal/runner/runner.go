// Package runner 移植旧版 ProcessRunner / CommandExecutor 的执行语义：
// 交互式 login shell、30s 超时、256KB 输出截断、进程组清理、direct 快路径。
package runner

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf8"
)

const (
	// DefaultTimeout 与旧版 CommandExecutor.defaultTimeout 一致。
	DefaultTimeout = 30 * time.Second
	// DefaultMaxOutputBytes 与旧版 ProcessRunner.defaultMaxOutputBytes 一致。
	DefaultMaxOutputBytes = 256 * 1024
	truncatedMarker       = "\n…（输出已截断）"
	// cancelFailure 是用户/应用主动取消时的失败文案。
	cancelFailure = "已取消"
	// outputWaitDelay 是进程退出后等待输出管道 EOF 的上限。命令自己退出后，
	// 若还有后台子孙进程（`foo &`、守护进程）占着 stdout/stderr，旧实现会一路等到
	// 30s 超时，把已经成功的命令报成「命令执行超时（30秒）」。
	outputWaitDelay = time.Second
)

// Outcome 是一次运行的结局，对应 Swift ExecutionResult。
type Outcome struct {
	Success  bool
	ExitCode int
	Output   string
	// Failure 仅在无法正常完成（超时/启动失败）时非空，文案与 AppError 一致。
	Failure string
}

var (
	envOnce       sync.Mutex
	loginEnv      map[string]string
	loginEnvSlice []string
	pathDirs      []string
	exeCache      = map[string]string{}
	envLoaded     bool
)

// ResetEnvironmentCache 仅测试使用。
func ResetEnvironmentCache() {
	envOnce.Lock()
	defer envOnce.Unlock()
	loginEnv, loginEnvSlice, pathDirs, envLoaded = nil, nil, nil, false
	exeCache = map[string]string{}
}

// LoginEnvironment 懒加载 login shell 环境（`/bin/zsh -l -c /usr/bin/env -0`），缓存。
func LoginEnvironment() map[string]string {
	env, _ := loginEnvironmentWithSlice()
	return env
}

func loginEnvironmentWithSlice() (map[string]string, []string) {
	envOnce.Lock()
	defer envOnce.Unlock()
	if envLoaded {
		return loginEnv, loginEnvSlice
	}
	envLoaded = true
	captured := captureLoginEnvironment()
	if captured == nil {
		captured = map[string]string{}
		for _, kv := range os.Environ() {
			if k, v, ok := strings.Cut(kv, "="); ok {
				captured[k] = v
			}
		}
	}
	loginEnv = captured
	loginEnvSlice = envSlice(captured)
	pathDirs = nil
	if p, ok := captured["PATH"]; ok {
		for _, d := range strings.Split(p, ":") {
			if d != "" {
				pathDirs = append(pathDirs, d)
			}
		}
	}
	exeCache = map[string]string{}
	return loginEnv, loginEnvSlice
}

// loginEnvTimeout 限制抓 login shell 环境的时间：.zshenv/.zprofile 里有交互等待或
// 网络调用时，第一次「直接执行」会一直挂着，而且持锁把其它调用方一起堵住。
var loginEnvTimeout = 5 * time.Second

// loginShell 抓环境用的命令；测试替换成慢脚本验证超时。
var loginShell = []string{"/bin/zsh", "-l", "-c", "/usr/bin/env -0"}

func captureLoginEnvironment() map[string]string {
	ctx, cancel := context.WithTimeout(context.Background(), loginEnvTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, loginShell[0], loginShell[1:]...)
	cmd.WaitDelay = outputWaitDelay
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = nil
	if err := cmd.Run(); err != nil {
		return nil
	}
	env := map[string]string{}
	for _, entry := range bytes.Split(out.Bytes(), []byte{0}) {
		k, v, ok := strings.Cut(string(entry), "=")
		if ok {
			env[k] = v
		}
	}
	if len(env) == 0 {
		return nil
	}
	return env
}

// ResolveExecutable 在缓存的 login PATH 中查找命令。
func ResolveExecutable(name string, env map[string]string) (string, bool) {
	if strings.HasPrefix(name, "/") {
		if isExecutable(name) {
			return name, true
		}
		return "", false
	}
	envOnce.Lock()
	if hit, ok := exeCache[name]; ok {
		envOnce.Unlock()
		return hit, true
	}
	dirs := pathDirs
	if len(dirs) == 0 {
		if p := env["PATH"]; p != "" {
			dirs = strings.Split(p, ":")
		}
	}
	envOnce.Unlock()
	for _, dir := range dirs {
		if dir == "" {
			continue
		}
		candidate := filepath.Join(dir, name)
		if isExecutable(candidate) {
			envOnce.Lock()
			exeCache[name] = candidate
			envOnce.Unlock()
			return candidate, true
		}
	}
	return "", false
}

func isExecutable(path string) bool {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return false
	}
	return info.Mode().Perm()&0o111 != 0
}

var shellMeta = [256]bool{
	'|': true, '&': true, ';': true, '<': true, '>': true, '(': true, ')': true,
	'$': true, '`': true, '"': true, '\'': true, '\\': true, '*': true, '?': true,
	'[': true, ']': true, '~': true, '#': true, '=': true, '%': true, '!': true,
	'\n': true, '\r': true,
}

var shellBuiltins = map[string]bool{
	"cd": true, "export": true, "unset": true, "alias": true, "unalias": true,
	"source": true, ".": true, "eval": true, "exec": true, "exit": true,
	"return": true, "set": true, "setopt": true, "shift": true, "trap": true,
	"umask": true, "wait": true, "jobs": true, "bg": true, "fg": true,
	"kill": true, "echo": true, "printf": true, "test": true, "[": true,
	"read": true, "type": true, "which": true, "command": true, "builtin": true,
	"local": true, "typeset": true, "declare": true, "readonly": true,
	"pushd": true, "popd": true, "dirs": true, "hash": true, "ulimit": true,
	"time": true, "true": true, "false": true,
}

// DirectPlan 复刻 CommandExecutor.directExecPlan：命令不含 shell 元字符且首词不是内建时，
// 用缓存环境直接启动可执行文件。
func DirectPlan(rawCommand string, env map[string]string) (string, []string, bool) {
	for i := 0; i < len(rawCommand); i++ {
		if shellMeta[rawCommand[i]] {
			return "", nil, false
		}
	}
	parts := strings.FieldsFunc(rawCommand, func(r rune) bool { return r == ' ' || r == '\t' })
	if len(parts) == 0 || parts[0] == "" || shellBuiltins[parts[0]] {
		return "", nil, false
	}
	path, ok := ResolveExecutable(parts[0], env)
	if !ok {
		return "", nil, false
	}
	return path, parts[1:], true
}

// ShellArgs 返回 shell 启动参数：交互式 `-i -l -c`，direct 模式 `-l -c`。
func ShellArgs(command string, direct bool) []string {
	if direct {
		return []string{"-l", "-c", command}
	}
	return []string{"-i", "-l", "-c", command}
}

// Command 是一次执行请求。
type Command struct {
	Command          string
	WorkingDirectory string // 可为空；支持 ~ 展开
	DirectExecution  bool
	Timeout          time.Duration // 0 → DefaultTimeout
	MaxOutputBytes   int           // 0 → DefaultMaxOutputBytes
}

// Handle 允许取消仍在运行的进程组。
type Handle struct {
	cmd        *exec.Cmd
	completion func(Outcome)
	mu         sync.Mutex
	done       bool
	killed     bool
}

// Cancel 终止进程组并回调取消结果；可重复调用，completion 只会被调用一次。
// 调用方（面板的自动执行）靠这次回调收尾：不回调时取消后行状态会一直停在「执行中…」，
// 只能等下次打开面板整体重置来掩盖。
func (h *Handle) Cancel() {
	h.mu.Lock()
	if h.done {
		h.mu.Unlock()
		return
	}
	h.done = true
	completion := h.completion
	cmd := h.cmd
	h.mu.Unlock()
	killGroup(cmd)
	if completion != nil {
		completion(Outcome{Failure: cancelFailure})
	}
}

// Run 异步执行，completion 在运行结束时调用（哪个 goroutine 不保证，调用方自行回主线程）。
func Run(c Command, completion func(Outcome)) *Handle {
	if completion == nil {
		completion = func(Outcome) {}
	}
	if c.Timeout <= 0 {
		c.Timeout = DefaultTimeout
	}
	if c.MaxOutputBytes <= 0 {
		c.MaxOutputBytes = DefaultMaxOutputBytes
	}
	timeout := c.Timeout
	cmd, directEnvSlice := build(c)
	handle := &Handle{cmd: cmd, completion: completion}

	buf := &limitBuffer{limit: c.MaxOutputBytes}
	cmd.Stdout = buf
	cmd.Stderr = buf
	cmd.WaitDelay = outputWaitDelay
	// 新会话而不是只开新进程组：`-i` 的交互 shell 会向控制终端要前台，
	// 而新进程组已不是终端的前台组，zsh 一收 SIGTTOU 就被停住，命令永远不跑
	// （表现为「执行超时」）。setsid 之后没有控制终端，交互 shell 不再抢前台；
	// 它同时是会话组长和进程组长，killGroup 的 kill(-pid) 照样能清干净子孙进程。
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if directEnvSlice != nil {
		cmd.Env = directEnvSlice
	}
	if c.WorkingDirectory != "" {
		dir := expandTilde(c.WorkingDirectory)
		info, err := os.Stat(dir)
		if err != nil || !info.IsDir() {
			// 旧实现静默忽略，命令会落到应用自身 cwd（launchd 下通常是 /），
			// 用户只看到一条莫名其妙的失败；这里直接报错并带上目录。
			finish(handle, func() { completion(Outcome{Failure: "工作目录不存在: " + c.WorkingDirectory}) })
			return handle
		}
		cmd.Dir = dir
	}

	if err := cmd.Start(); err != nil {
		handle.mu.Lock()
		handle.done = true
		handle.mu.Unlock()
		completion(Outcome{Failure: "命令执行失败: " + err.Error()})
		return handle
	}

	// 计时器必须在 Start 成功之后再启动：否则超时先触发时 cmd.Process 还是 nil，
	// killGroup 空转，命令随后照常启动并在后台跑，用户却收到「执行超时」。
	timer := time.AfterFunc(timeout, func() {
		handle.mu.Lock()
		if handle.done {
			handle.mu.Unlock()
			return
		}
		handle.killed = true
		handle.mu.Unlock()
		killGroup(cmd)
		finish(handle, func() { completion(timeoutOutcome(timeout)) })
	})

	go func() {
		err := cmd.Wait()
		timer.Stop()
		handle.mu.Lock()
		already := handle.done
		handle.done = true
		killed := handle.killed
		handle.mu.Unlock()
		if already {
			return
		}
		if killed {
			return // 超时路径已经回调
		}
		out := strings.ToValidUTF8(buf.String(), "\uFFFD")
		if buf.truncated {
			out = trimIncompleteUTF8(out) + truncatedMarker
		}
		var exitErr *exec.ExitError
		code := 0
		if errors.Is(err, exec.ErrWaitDelay) {
			// 命令本身已正常退出（非零退出码会返回 ExitError），只是有后台子孙进程
			// 还占着输出管道，收尾由 WaitDelay 强制完成，按成功处理。
			err = nil
		}
		if errors.As(err, &exitErr) {
			code = exitErr.ExitCode()
		} else if err != nil {
			completion(Outcome{Failure: "命令执行失败: " + err.Error()})
			return
		}
		completion(Outcome{Success: code == 0, ExitCode: code, Output: out})
	}()
	return handle
}

func finish(h *Handle, cb func()) {
	h.mu.Lock()
	if h.done {
		h.mu.Unlock()
		return
	}
	h.done = true
	h.mu.Unlock()
	cb()
}

func build(c Command) (*exec.Cmd, []string) {
	if c.DirectExecution {
		env, slice := loginEnvironmentWithSlice()
		if path, args, ok := DirectPlan(c.Command, env); ok {
			return exec.Command(path, args...), slice
		}
		return exec.Command("/bin/zsh", ShellArgs(c.Command, true)...), slice
	}
	return exec.Command("/bin/zsh", ShellArgs(c.Command, false)...), nil
}

func timeoutOutcome(timeout time.Duration) Outcome {
	seconds := int((timeout + time.Second - 1) / time.Second)
	return Outcome{Failure: "命令执行超时（" + strconv.Itoa(seconds) + "秒）"}
}

func killGroup(cmd *exec.Cmd) {
	if cmd == nil || cmd.Process == nil {
		return
	}
	pid := cmd.Process.Pid
	if pid > 0 {
		_ = syscall.Kill(-pid, syscall.SIGKILL)
	}
	_ = cmd.Process.Kill()
}

func envSlice(env map[string]string) []string {
	out := make([]string, 0, len(env))
	for k, v := range env {
		out = append(out, k+"="+v)
	}
	return out
}

func expandTilde(path string) string {
	if path == "~" || strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err == nil {
			return home + strings.TrimPrefix(path, "~")
		}
	}
	return path
}

type limitBuffer struct {
	buf       bytes.Buffer
	limit     int
	truncated bool
}

func (b *limitBuffer) Write(p []byte) (int, error) {
	n := len(p)
	remaining := b.limit - b.buf.Len()
	if remaining > 0 {
		take := min(n, remaining)
		b.buf.Write(p[:take])
		if n > remaining {
			b.truncated = true
		}
	} else {
		b.truncated = true
	}
	return n, nil
}

func (b *limitBuffer) String() string { return b.buf.String() }

// trimIncompleteUTF8 截断到完整 UTF-8 边界（与 Swift trimmedTrailingIncompleteUTF8 等价）。
func trimIncompleteUTF8(s string) string {
	data := []byte(s)
	if len(data) == 0 {
		return s
	}
	start := len(data) - 1
	for k := 0; k < 3 && start > 0 && data[start]&0xC0 == 0x80; k++ {
		start--
	}
	if data[start]&0xC0 == 0x80 {
		return s // 前导字节本身就是续字节：与旧实现一样原样返回
	}
	_, size := utf8.DecodeRune(data[start:])
	if start+size > len(data) {
		return string(data[:start])
	}
	return s
}
