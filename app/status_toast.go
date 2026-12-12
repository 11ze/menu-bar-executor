package main

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// 结果反馈只有两种寿命，用 mygo 自带的 toast 表达，不再占头部一行：
//
//   - notify  成功和一般提示（含「名字重复」这类输入不合法）：框架默认 4 秒
//     后自己走，指针停在上面时暂停计时。
//   - notifyFail  系统或写盘失败：红底、不自己消失，带一个能关掉它的按钮。
//
// 「试跑」的等待不在这里：它落在底栏按钮上（见 runBtn），限时提示猜不准要跑
// 多久。两者都由 ui.Context 管理，计时器、层级、深色适配都是框架的。

// windowUI 取当前窗口的 ui.Context。mygo 只在窗口的视图、事件处理器和
// Window.Update 里设当前上下文，别处调用 ui.Current 会 panic；而它没有
// 「当前有没有窗口」的公开查询，所以探一次，取不到就当没有。
func windowUI() (*ui.Context, bool) {
	var ctx *ui.Context
	ok := true
	func() {
		defer func() {
			if recover() != nil {
				ctx, ok = nil, false
			}
		}()
		ctx = ui.Current()
	}()
	return ctx, ok
}

// notify 报告一次成功或提示，4 秒后自己消失。没有窗口（单测直接调业务函数）
// 时没人看提示，直接跳过。
func notify(msg string) {
	if msg == "" {
		return
	}
	if ctx, ok := windowUI(); ok {
		ctx.Toast(msg)
	}
}

// notifyFail 报告一次失败，留到用户关掉。detail 非空时放进第二行，
// 并给一个「复制详情」按钮，长路径不用挤在正文里。
//
// 框架的 toast 不给关的办法，除非它带 Action：不自己超时的那种（Timeout
// -1）没有 Action 就没有按钮，Esc 也只在按钮上生效，一条失败会永远压在
// 窗口上。所以 detail 为空时挂「关闭」，点了照框架的规矩先关再跑
// OnAction（这里是空的）。
//
// ID 按 title 取，同类失败再来一次就替换旧的，不堆一屏。
func notifyFail(title, detail string) {
	ctx, ok := windowUI()
	if !ok {
		return
	}
	t := ui.Toast{ID: "fail:" + title, Title: title, Type: "error", Timeout: -1}
	if detail == "" {
		t.Action = "关闭"
	} else {
		t.Description = detail
		t.Action = "复制详情"
		t.OnAction = func() { mygo.Clipboard.WriteText(title + "：" + detail) }
	}
	ctx.AddToast(t)
}
