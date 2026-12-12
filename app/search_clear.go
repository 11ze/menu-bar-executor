package main

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// searchClear 在输入框内部右侧放一个清空按钮：有内容才出现，点了清空并保持焦点。
// 绝对定位不占文本宽度，出现或隐藏时输入的文字不会左右跳。
//
// 面板的搜索框已改用原生 ui.SearchField（放大镜和清空按钮都由框架画），
// 这里只给命令库的搜索框用：它要动态占位，框架的 SearchField 固定占位
// 为「Search」，还不支持换。
func searchClear(query *ui.Signal[string]) {
	ui.Show(func() bool { return query.Get() != "" }, func() {
		ui.Box().Style(style.Of(
			style.Position(style.Absolute), style.Top(0), style.Bottom(0), style.Right(6), style.Justify(style.Center),
		)).Children(func() {
			ui.Box().Style(style.Of(
				style.Width(16), style.Height(16), style.Radius(8),
				style.Background(colMuted.Alpha(0.45)),
				style.Hover(style.Background(colMuted.Alpha(0.7))),
				style.Cursor(style.CursorDefault),
			)).Role(ui.RoleButton).Label("清空搜索").
				KeepFocus().
				OnClick(func() { query.Set("") }).
				Draw(func(p *ui.Painter, r ui.Rect) {
					k := r.W * 0.3
					var x ui.Path
					x.MoveTo(r.X+k, r.Y+k).LineTo(r.X+r.W-k, r.Y+r.H-k)
					x.MoveTo(r.X+r.W-k, r.Y+k).LineTo(r.X+k, r.Y+r.H-k)
					p.StrokePath(&x, 1.5, colSurface)
				})
		})
	})
}
