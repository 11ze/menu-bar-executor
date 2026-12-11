package main

import (
	"strings"
	"testing"

	"menubar-executor/internal/runner"
)

// 行内状态只用截断文本显示，但点它复制要拿到完整输出：
// 之前把截断后的 160 字直接写进剪贴板，用户以为复制了全部。
func TestAutoStateKeepsFullOutput(t *testing.T) {
	long := strings.Repeat("output ", 100)
	st := autoStateFor(runner.Outcome{Success: true, Output: long})
	if got := len([]rune(st.Text)); got != 160 {
		t.Errorf("显示文本应截断到 160 字，实际 %d", got)
	}
	if !strings.HasPrefix(long, st.Text) {
		t.Error("显示文本应是完整输出的前缀")
	}
	if st.Full != strings.TrimSpace(long) {
		t.Errorf("Full 必须是完整输出（仅去首尾空白），长度 %d != %d", len(st.Full), len(long))
	}
	if st.Failed {
		t.Error("成功不该标失败")
	}

	// 失败且没有输出时显示失败原因（超时/启动失败）。
	st = autoStateFor(runner.Outcome{Success: false, Failure: " 已超时（30s） "})
	if st.Text != "已超时（30s）" || st.Full != "已超时（30s）" || !st.Failed {
		t.Errorf("失败原因应去掉首尾空白并标失败: %+v", st)
	}

	// 连原因都没有时给兜底文案，别显示空白。
	st = autoStateFor(runner.Outcome{Success: false})
	if st.Text != "执行失败" || !st.Failed {
		t.Errorf("缺原因时用兜底文案: %+v", st)
	}
}

// 成功但没有输出（true、mkdir -p 之类）时行内必须给占位文案：
// 之前 Text 为空，整块状态不渲染，用户以为命令没执行。
// 占位文案不能进剪贴板，Full 保持空。
func TestAutoStateEmptySuccessShowsPlaceholder(t *testing.T) {
	st := autoStateFor(runner.Outcome{Success: true, Output: "  \n "})
	if st.Text != "无输出" {
		t.Errorf("空输出应显示「无输出」, got %q", st.Text)
	}
	if st.Full != "" {
		t.Errorf("Full 应保持空，避免把占位文案复制出去, got %q", st.Full)
	}
	if st.Failed {
		t.Error("空成功不该标失败")
	}
}
