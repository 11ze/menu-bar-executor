package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestPanelClosesOnlyThroughHide 保证除 hide() 外没有代码绕过它直接调 panel.Hide()，
// 避免漏掉取消自动执行、落盘窗口几何与延时恢复输入法。
func TestPanelClosesOnlyThroughHide(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatalf("列源文件失败: %v", err)
	}
	hideBody := funcBody(t, "main.go", "func (a *app) hide() {")
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		raw := readFileString(t, f)
		if f == "main.go" {
			raw = strings.Replace(raw, hideBody, "", 1)
		}
		if strings.Contains(stripCommentLines(raw), ".panel.Hide(") {
			t.Errorf("%s 直接调了 panel.Hide()：面板关闭要经 hide()，否则关面板后输入法不恢复", f)
		}
	}
}

func stripCommentLines(src string) string {
	var b strings.Builder
	for _, line := range strings.Split(src, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "//") {
			continue
		}
		b.WriteString(line)
		b.WriteString("\n")
	}
	return b.String()
}

func funcBody(t *testing.T, file, signature string) string {
	t.Helper()
	src := readFileString(t, file)
	from := strings.Index(src, signature)
	if from < 0 {
		t.Fatalf("%s 里找不到 %q", file, signature)
	}
	rest := src[from:]
	end := strings.Index(rest, "\n}\n")
	if end < 0 {
		t.Fatalf("%s 里 %q 的函数体没有收尾", file, signature)
	}
	return rest[:end+2]
}

func readFileString(t *testing.T, file string) string {
	t.Helper()
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatalf("读 %s 失败: %v", file, err)
	}
	return string(b)
}
