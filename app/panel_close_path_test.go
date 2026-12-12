package main

// 面板的关闭只该有一条路：hide()。
//
// 关面板时要恢复输入法，而且必须排在窗口真的隐藏之后（理由见
// restoreInputSourceAfter）。可是这条顺序和「谁在关面板」go test 都测不到：
// 真窗口要在 app runloop 里才有，单测造不出来。能测的是源码层面的两条：
//
//  1. 没有别处绕开 hide() 自己调 panel.Hide()——⌘E 打开命令库曾经就是这么关的，
//     那条路关完面板输入法不恢复。
//  2. hide() 把隐藏动作交给了 restoreInputSourceAfter，而不是自己先 Hide 再
//     单独调恢复：顺序反了就是「关了面板输入法没变」那个 bug。

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestPanelClosesOnlyThroughHide 盯住「面板只有 hide() 一个关闭出口」。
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
		// hide() 自己允许碰 panel.Hide（它就是关闭的出口），其余文件一律不许。
		if f == "main.go" {
			raw = strings.Replace(raw, hideBody, "", 1)
		}
		if strings.Contains(stripCommentLines(raw), ".panel.Hide(") {
			t.Errorf("%s 直接调了 panel.Hide()：面板关闭要经 hide()，否则关面板后输入法不恢复", f)
		}
	}

	// hide() 必须把 Hide 作为 ACTION 传进去，恢复输入法才排在隐藏之后。
	if !strings.Contains(hideBody, "restoreInputSourceAfter(a.panel.Hide)") {
		t.Fatalf("hide() 该把隐藏动作交给 restoreInputSourceAfter（先隐藏、后恢复输入法），现在的实现是：\n%s", hideBody)
	}
}

// stripCommentLines 去掉整行注释：注释里提到 panel.Hide() 不算调用。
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

// funcBody 取 file 里 signature 那个函数从签名到顶格右花括号的源码。
// 顶格 "}" 才算函数结束：内层闭包的收尾都是缩进的。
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
