package runner

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

func run(t *testing.T, c Command) Outcome {
	t.Helper()
	ch := make(chan Outcome, 1)
	Run(c, func(o Outcome) { ch <- o })
	select {
	case o := <-ch:
		return o
	case <-time.After(c.Timeout + 10*time.Second):
		t.Fatal("run did not finish")
		return Outcome{}
	}
}

func TestSuccessOutput(t *testing.T) {
	o := run(t, Command{Command: "echo hello"})
	if !o.Success || o.ExitCode != 0 || strings.TrimSpace(o.Output) != "hello" {
		t.Fatalf("got %+v", o)
	}
}

func TestNonZeroExit(t *testing.T) {
	o := run(t, Command{Command: "exit 7"})
	if o.Success || o.ExitCode != 7 {
		t.Fatalf("got %+v", o)
	}
}

func TestTimeoutKillsProcessGroup(t *testing.T) {
	pidFile := filepath.Join(t.TempDir(), "child.pid")
	o := run(t, Command{
		Command: fmt.Sprintf(`sh -c 'echo $$ > %s; exec sleep 60' & wait`, pidFile),
		Timeout: 1 * time.Second,
	})
	if o.Failure != "命令执行超时（1秒）" {
		t.Fatalf("got %+v", o)
	}
	time.Sleep(300 * time.Millisecond)
	data, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatalf("child pid file: %v", err)
	}
	var pid int
	fmt.Sscanf(string(data), "%d", &pid)
	if pid <= 0 {
		t.Fatalf("bad pid %q", data)
	}
	if err := syscall.Kill(pid, 0); err == nil {
		t.Fatalf("child %d still alive after timeout", pid)
	}
}

func TestWorkingDirectory(t *testing.T) {
	dir := t.TempDir()
	o := run(t, Command{Command: "pwd", WorkingDirectory: dir})
	if !o.Success {
		t.Fatalf("got %+v", o)
	}
	// macOS 的 /var 是 /private/var 的符号链接。
	want, _ := filepath.EvalSymlinks(dir)
	got, _ := filepath.EvalSymlinks(strings.TrimSpace(o.Output))
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

// TestBackgroundChildDoesNotReportTimeout 覆盖「命令本身瞬间结束、后台子进程仍占着输出管道」
// 的场景：旧实现会一直等管道 EOF，把成功的命令报成「命令执行超时」。
func TestBackgroundChildDoesNotReportTimeout(t *testing.T) {
	pidFile := filepath.Join(t.TempDir(), "bg.pid")
	start := time.Now()
	o := run(t, Command{
		Command: fmt.Sprintf(`sh -c 'echo hi; sleep 30 & echo $! > %s'`, pidFile),
		Timeout: 10 * time.Second,
	})
	elapsed := time.Since(start)
	if data, err := os.ReadFile(pidFile); err == nil {
		var pid int
		if _, err := fmt.Sscanf(string(data), "%d", &pid); err == nil && pid > 0 {
			_ = syscall.Kill(pid, syscall.SIGKILL)
		}
	}
	if !o.Success || o.ExitCode != 0 || strings.TrimSpace(o.Output) != "hi" {
		t.Fatalf("got %+v after %s", o, elapsed.Round(100*time.Millisecond))
	}
	if elapsed > 5*time.Second {
		t.Fatalf("took %s, want return right after the command exits", elapsed.Round(100*time.Millisecond))
	}
}

func TestTruncation(t *testing.T) {
	o := run(t, Command{Command: "printf 'a%.0s' {1..5000}", MaxOutputBytes: 1000})
	if !o.Success {
		t.Fatalf("got %+v", o)
	}
	if !strings.HasSuffix(o.Output, "…（输出已截断）") {
		t.Fatalf("missing marker: %q", o.Output)
	}
	if n := len(o.Output) - len("…（输出已截断）") - 1; n != 1000 {
		t.Fatalf("kept %d bytes, want 1000", n)
	}
}

func TestDirectPlan(t *testing.T) {
	env := LoginEnvironment()
	if _, _, ok := DirectPlan("echo hi", env); ok {
		t.Fatal("builtin must not be direct-executed")
	}
	if _, _, ok := DirectPlan("echo hi | cat", env); ok {
		t.Fatal("shell meta must not be direct-executed")
	}
	if path, args, ok := DirectPlan("/bin/echo hi there", env); !ok || path != "/bin/echo" || len(args) != 2 {
		t.Fatalf("got %q %v %v", path, args, ok)
	}
}

func TestInteractiveLoginPath(t *testing.T) {
	env := LoginEnvironment()
	if _, ok := env["PATH"]; !ok {
		t.Fatal("login env has no PATH")
	}
	o := run(t, Command{Command: "echo $PATH"})
	if !strings.Contains(o.Output, "/usr/bin") {
		t.Fatalf("PATH %q", o.Output)
	}
}

// TestWorkingDirectoryMissing 校验工作目录不存在时立即报错并带上目录名：
// 旧实现静默忽略，命令会落到应用自身 cwd（launchd 下通常是 /），用户只看到莫名失败。
func TestWorkingDirectoryMissing(t *testing.T) {
	o := run(t, Command{Command: "pwd", WorkingDirectory: "/nonexistent-mbe-dir"})
	if o.Success || o.Failure != "工作目录不存在: /nonexistent-mbe-dir" {
		t.Fatalf("got %+v", o)
	}
}

// TestCancelCallsCompletionOnce 校验取消后回调一次「已取消」：面板的自动执行行
// 靠这次回调收尾，不回调就一直停在「执行中…」；重复 Cancel 不能重复回调。
func TestCancelCallsCompletionOnce(t *testing.T) {
	var mu sync.Mutex
	var got []Outcome
	h := Run(Command{Command: "sleep 30", Timeout: 10 * time.Second}, func(o Outcome) {
		mu.Lock()
		got = append(got, o)
		mu.Unlock()
	})
	time.Sleep(300 * time.Millisecond) // 等进程真正启动，避免取消落在 Start 之前
	h.Cancel()
	h.Cancel()
	deadline := time.Now().Add(5 * time.Second)
	for {
		mu.Lock()
		n := len(got)
		mu.Unlock()
		if n > 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("cancel did not call completion")
		}
		time.Sleep(20 * time.Millisecond)
	}
	time.Sleep(300 * time.Millisecond) // 留出时间暴露第二次回调
	mu.Lock()
	defer mu.Unlock()
	if len(got) != 1 || got[0].Failure != cancelFailure {
		t.Fatalf("got %+v", got)
	}
}

// TestTimeoutCallsCompletionOnce 校验超时只回调一次：超时路径已经汇报，
// 收尾的 goroutine 不能再补一次，否则面板行状态会被后一次覆盖。
func TestTimeoutCallsCompletionOnce(t *testing.T) {
	var mu sync.Mutex
	var got []Outcome
	Run(Command{Command: "sleep 30", Timeout: 200 * time.Millisecond}, func(o Outcome) {
		mu.Lock()
		got = append(got, o)
		mu.Unlock()
	})
	time.Sleep(2 * time.Second)
	mu.Lock()
	defer mu.Unlock()
	if len(got) != 1 || got[0].Failure != "命令执行超时（1秒）" {
		t.Fatalf("got %+v", got)
	}
}

// TestChildRunsInOwnSession 校验命令跑在自己的会话里。只开新进程组（Setpgid）时，
// 在终端里跑测试或从终端启动应用，交互 shell 会向控制终端抢前台，被 SIGTTOU 停住，
// 命令一直不执行，用户只看到「命令执行超时」。独立会话没有控制终端，shell 不会被停。
func TestChildRunsInOwnSession(t *testing.T) {
	h := Run(Command{Command: "sleep 30", Timeout: 10 * time.Second}, func(Outcome) {})
	defer h.Cancel()
	if h.cmd.Process == nil {
		t.Fatal("command did not start")
	}
	pid := h.cmd.Process.Pid
	own, err := syscall.Getsid(0)
	if err != nil {
		t.Fatalf("getsid self: %v", err)
	}
	sid, err := syscall.Getsid(pid)
	if err != nil {
		t.Fatalf("getsid child: %v", err)
	}
	if sid == own {
		t.Fatalf("命令和测试进程同在会话 %d：有控制终端时会被 SIGTTOU 停住", sid)
	}
	if sid != pid {
		t.Fatalf("会话 ID %d 不是命令自己的 pid %d", sid, pid)
	}
}

// TestLoginEnvironmentTimeout 校验抓 login shell 环境超时后放弃（返回 nil，
// 由 LoginEnvironment 回落到 os.Environ），而不是把首次「直接执行」永久挂住。
func TestLoginEnvironmentTimeout(t *testing.T) {
	origShell, origTimeout := loginShell, loginEnvTimeout
	loginShell = []string{"/bin/sh", "-c", "exec /bin/sleep 30"}
	loginEnvTimeout = 200 * time.Millisecond
	t.Cleanup(func() { loginShell, loginEnvTimeout = origShell, origTimeout })

	start := time.Now()
	env := captureLoginEnvironment()
	elapsed := time.Since(start)
	if env != nil {
		t.Fatalf("want nil env on timeout, got %d entries", len(env))
	}
	if elapsed > 3*time.Second {
		t.Fatalf("took %s", elapsed)
	}
}
