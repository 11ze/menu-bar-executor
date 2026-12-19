package main

// 演示视频的渲染入口：把应用真实的面板视图（app.view）放进 mygo 的
// render.Composition，按剧本逐帧改搜索词与选中行，编码成 mp4。
//
// 为什么放在 test 文件里：app/ 是 package main，外部模块无法 import 它的
// 视图代码；带 build tag 另开一个 main 包会与 app.main 冲突。用 go test
// 加环境变量门控是唯一既能复用真实视图、又不隔断 product 代码的位置。
// 默认的 go test ./... 会跳过，只有 scripts/render-demo.sh 设置 MBE_DEMO=1。
//
// 视频是构建产物，不入库：改完界面重跑脚本即可得到与产品一致的画面。

import (
	"context"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/plugins/render"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"menubar-executor/internal/config"
	"menubar-executor/internal/palette"
	"menubar-executor/internal/runner"
)

const (
	demoFPS = 30
	// demoScale 是每个 DIP 的像素数，与 Retina 上真实面板一致。
	demoScale = 2
	// 画布在面板四周留背景和阴影的余量，底部留给字幕。
	// 面板自己会被画一张圆角浮层卡片，贴边就没有阴影可落。
	demoPadX     = 28
	demoPadTop   = 28
	demoCaptionH = 56
	// demoPanelH 是面板首启动的默认高度，等于全量命令列表下 panelHeightFor 的结果。
	// 高度不随命令行数变：拖过尺寸的产品行为就是定高，画面照实拍。
	demoPanelH    = 332
	demoWidthDIP  = panelWidth + demoPadX*2
	demoHeightDIP = demoPadTop + demoPanelH + demoCaptionH
	// 面板卡片圆角与 page 样式的 Radius(16) 一致，投影才跟着圆角走。
	demoPanelRadius = 16
	// demoCaptionFade 是新字幕淡入的帧数。
	demoCaptionFade = 2
	// demoCaptionFadeOut 是收尾字幕淡出的帧数，循环回首帧时字幕不硬跳。
	demoCaptionFadeOut = 10
)

// 剧本里用到的命令 ID，行内自执行状态按它挂到对应行上。
const demoAutoCommandID = "9C1D2A70-1111-4E4B-9E0C-000000000003"

// demoCommands 是演示用的配置：两个分组五条命令，取值贴近真实用法。
func demoCommands() ([]config.Command, []string) {
	git, sys := "Git", "系统"
	return []config.Command{
		{ID: "9C1D2A70-1111-4E4B-9E0C-000000000001", Name: "查看改动", Command: "git status -sb", Notification: true, Group: &git},
		{ID: "9C1D2A70-1111-4E4B-9E0C-000000000002", Name: "拉取最新代码", Command: "git pull --rebase", Notification: true, Group: &git},
		{ID: demoAutoCommandID, Name: "清理 Xcode 缓存", Command: "rm -rf ~/Library/Developer/Xcode/DerivedData", Notification: true, Group: &sys, AutoExecute: true},
		{ID: "9C1D2A70-1111-4E4B-9E0C-000000000004", Name: "查看端口占用", Command: "lsof -iTCP -sTCP:LISTEN -P", Notification: true, Group: &sys},
		{ID: "9C1D2A70-1111-4E4B-9E0C-000000000005", Name: "重启菜单栏", Command: "killall MenuBarExecutor", Notification: true, Group: &sys, DirectExecution: true},
	}, []string{git, sys}
}

// demoApp 造一个只有信号、没有窗口的 app：view 需要的东西全在这里。
func demoApp() *app {
	cmds, order := demoCommands()
	a := &app{
		sys:     defaultSysDeps(),
		query:   ui.NewSignal(""),
		model:   ui.NewSignalFunc(palette.Model{}, modelEqual),
		sel:     ui.NewSignal(""),
		auto:    ui.NewSignalFunc(map[string]autoState{}, maps.Equal),
		handles: map[string]*runner.Handle{},
		store:   config.NewStore("", config.Settings{Commands: cmds, GroupOrder: order}),
	}
	a.rebuild()
	return a
}

// demoFrame 是一帧面板的状态：搜索词、选中第几条命令（0 基）、
// 行内自执行状态、底部字幕。字幕只是视频的说明文字，不进产品界面。
type demoFrame struct {
	query   string
	row     int
	auto    map[string]autoState
	caption string
}

// demoScript 把剧本展开成逐帧状态：打字与退格按字符推进，其余是停留。
// 全程只改应用自己的信号，不引入演示专用的界面状态。
func demoScript() []demoFrame {
	var (
		out     []demoFrame
		query   string
		row     int
		auto    map[string]autoState
		caption string
	)
	hold := func(n int) {
		for range n {
			out = append(out, demoFrame{query: query, row: row, auto: auto, caption: caption})
		}
	}
	say := func(text string, n int) {
		caption = text
		hold(n)
	}
	text := func(s string, perChar int) {
		for _, r := range s {
			query += string(r)
			hold(perChar)
		}
	}
	backspace := func(perChar int) {
		for query != "" {
			runes := []rune(query)
			query = string(runes[:len(runes)-1])
			hold(perChar)
		}
	}

	// 1. 空面板：命令按分组排好。
	say("快捷键呼出命令面板", 40)
	// 2. 标了自动执行的命令自己开始执行。
	caption = "自动执行的命令，打开就执行"
	auto = map[string]autoState{demoAutoCommandID: {Loading: true}}
	hold(50)
	// 3. 结果落在行内。
	caption = "结果直接留在行内"
	auto = map[string]autoState{demoAutoCommandID: {Text: "已清理 1.2 GB", Full: "已清理 1.2 GB"}}
	hold(40)
	// 4. 按名称筛：中文名里的英文片段也命中，命中区间高亮。
	say("中文名里的英文也能搜", 10)
	text("xcode", 5)
	hold(34)
	// 5. 拼音首字母命中。
	backspace(3)
	say("敲 qx 就能搜到", 12)
	text("qx", 6)
	hold(34)
	// 6. 上下方向键在 qx 留下的两条里换选中行。
	say("方向键选行", 14)
	row = 1
	hold(18)
	row = 0
	hold(12)
	// 7. 清空回到全部命令。
	backspace(3)
	say("清空搜索回到全部命令", 42)
	// 8. 敲到没结果才说空态：z 还有 3 条命中，zz 起才是空列表。
	text("z", 5)
	caption = "没有匹配时的空态"
	text("zz", 5)
	hold(30)
	backspace(3)
	// 9. 待命：清掉行内结果并淡出字幕，循环回首帧时画面一致。
	auto = map[string]autoState{}
	say("常用命令都在一个面板里", 50)
	hold(demoCaptionFadeOut)
	return out
}

// applyDemoFrame 把一帧的剧本写进面板的信号，并在同一帧内重建列表。
func applyDemoFrame(a *app, f demoFrame) {
	if a.query.Peek() != f.query {
		a.query.Set(f.query)
		// 不等下一帧的 watcher：本帧就按新搜索词重建，画面不会滞后一帧。
		a.rebuild()
	}
	if f.auto != nil {
		a.auto.Set(f.auto)
	}
	cur := a.model.Peek()
	m := cur.UpdatingSelectedIndex(demoRowIndex(cur, f.row))
	a.model.Set(m)
	a.sel.Set(selectedKey(m))
	if a.list != nil && m.SelectedIndex >= 0 {
		a.list.ScrollTo(m.SelectedIndex, 0)
	}
}

// demoRowIndex 把「第几条命令」换成列表里的绝对下标。逐帧按绝对位置设，
// 免得同一个 row 值在每一帧上继续往下挪。
func demoRowIndex(m palette.Model, row int) int {
	seen := 0
	for i, it := range m.Items {
		if !it.IsCommand() {
			continue
		}
		if seen == row {
			return i
		}
		seen++
	}
	return -1
}

// demoCaptionAlpha 是每帧字幕的不透明度：换字幕的头几帧淡入，视线不用追着文字跳；
// 最后几帧淡出，gif 循环回首帧时字幕不会从满不透明硬切。
func demoCaptionAlpha(script []demoFrame) []float32 {
	alpha := make([]float32, len(script))
	start := 0
	for i, f := range script {
		if i > 0 && f.caption != script[i-1].caption {
			start = i
		}
		alpha[i] = min(float32(i-start+1)/demoCaptionFade, 1)
	}
	for i := range demoCaptionFadeOut {
		idx := len(alpha) - 1 - i
		alpha[idx] = min(alpha[idx], float32(i)/demoCaptionFadeOut)
	}
	return alpha
}

// demoComposition 组装合成：渐变背景上的固定高度面板卡片 + 底部字幕。
func demoComposition(a *app, script []demoFrame) render.Composition {
	alphas := demoCaptionAlpha(script)
	alpha := ui.NewSignal(alphas[0])
	caption := ui.NewSignal(script[0].caption)
	return render.Composition{
		Width:  demoWidthDIP * demoScale,
		Height: demoHeightDIP * demoScale,
		Scale:  demoScale,
		FPS:    demoFPS,
		Frames: len(script),
		// 背景与渐变底色同色：圆角外侧不露白边。
		Background: demoBackdropEnd,
		View: func(f render.Frame) {
			ui.WatchFunc(func() int { return f.Index() }, func(cur, _ int) {
				if cur >= 0 && cur < len(script) {
					applyDemoFrame(a, script[cur])
					alpha.Set(alphas[cur])
					caption.Set(script[cur].caption)
				}
			}, func(x, y int) bool { return x == y })
			ui.Column().Style(demoRoot).Children(func() {
				ui.Column().Style(demoSlot).Children(func() {
					ui.Column().Style(demoPanel).Children(func() {
						a.view()
					})
				})
				ui.Row().Style(demoCaptionBar).Children(func() {
					ui.Text(func() string { return caption.Get() }).Style(s.Of(demoCaptionText, s.Opacity(func() float32 { return alpha.Get() })))
				})
			})
		},
	}
}

// 演示画布的背景：一段柔和的蓝灰渐变，让白卡片浮起来。
var (
	demoBackdropEnd = s.RGB(0xd6, 0xdf, 0xef)
	demoBackdrop    = ui.LinearGradient{From: s.RGB(0xeb, 0xf0, 0xf9), To: demoBackdropEnd, Angle: 180}
	demoRoot        = s.Of(
		s.Width(s.Fill), s.Height(s.Fill), s.Direction(s.Vertical),
		s.Padding(demoPadTop, demoPadX, 0, demoPadX),
		s.Background(demoBackdropEnd), ui.GradientFill(demoBackdrop),
	)
	demoSlot  = s.Of(s.Width(s.Fill), s.Height(demoPanelH))
	demoPanel = s.Of(
		s.Width(s.Fill), s.Height(demoPanelH), s.Radius(demoPanelRadius),
		// 两层投影：大而散的一层托起卡片，贴边的一层交代边界。
		s.Shadow(
			s.BoxShadow{Y: 16, Blur: 32, Spread: -6, Color: s.RGBA(0x0f, 0x1b, 0x33, 0.22)},
			s.BoxShadow{Y: 2, Blur: 5, Color: s.RGBA(0x0f, 0x1b, 0x33, 0.10)},
		),
	)
	demoCaptionBar = s.Of(
		s.Width(s.Fill), s.Height(demoCaptionH), s.Direction(s.Horizontal),
		s.Align(s.Center), s.Justify(s.Center),
	)
	// 19 DIP、600 字重配 #2c3547：渐变底色上对比度约 9.3:1，缩到 README 宽度仍清楚。
	demoCaptionText = s.Of(
		s.FontSize(19), s.FontWeight(600),
		s.SingleLine(true), s.TextColor(s.RGB(0x2c, 0x35, 0x47)),
	)
)

// TestDemoPanelHeightMatchesProduct 钉住演示面板与产品等高：demoPanelH 要在 init 期可用，
// 不能现场调 panelHeightFor，产品改了默认高度时这条先红。
func TestDemoPanelHeightMatchesProduct(t *testing.T) {
	if got := panelHeightFor(demoApp().model.Peek().Items); got != demoPanelH {
		t.Fatalf("panelHeightFor = %d，demoPanelH = %d", got, demoPanelH)
	}
}

// TestRenderDemo 渲染演示视频。只有 MBE_DEMO=1 时运行，用 scripts/render-demo.sh 调用。
func TestRenderDemo(t *testing.T) {
	if os.Getenv("MBE_DEMO") == "" {
		t.Skip("设置 MBE_DEMO=1 才渲染演示视频（见 scripts/render-demo.sh）")
	}
	if testing.Short() {
		t.Skip("-short 跳过演示视频渲染")
	}
	out := os.Getenv("MBE_DEMO_OUT")
	if out == "" {
		out = filepath.Join(os.TempDir(), "mbe-demo", "menubar-executor-demo.mp4")
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		t.Fatalf("创建输出目录: %v", err)
	}
	script := demoScript()
	comp := demoComposition(demoApp(), script)
	start := time.Now()
	err := render.Video(context.Background(), comp, out, render.Options{
		// 视图跨帧保存状态（a 的信号），只能单 worker 顺序渲染。
		Workers: 1,
		Progress: func(p render.Progress) {
			if p.Done%60 == 0 {
				t.Logf("帧 %d/%d %.1fs %s", p.Done, p.Frames, p.Elapsed.Seconds(), p.Renderer)
			}
		},
	})
	if err != nil {
		t.Fatalf("render.Video: %v", err)
	}
	elapsed := time.Since(start)
	st, err := os.Stat(out)
	if err != nil {
		t.Fatalf("读取产物: %v", err)
	}
	t.Logf("已渲染 %s：%d×%d，%d 帧 / %.1fs，%.2f MB，用时 %s",
		out, comp.Width, comp.Height, comp.Frames, float64(comp.Frames)/demoFPS,
		float64(st.Size())/1e6, elapsed.Round(time.Millisecond))
	fmt.Printf("演示视频：%s（%.2f MB）\n", out, float64(st.Size())/1e6)
}
