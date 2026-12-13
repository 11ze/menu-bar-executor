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
	// 视频画布是固定的：render 的尺寸按合成定，不能逐帧变，因此这里用
	// 面板在「全量列表」时的高度。算法同 fitPanelHeight：
	// 56 固定 + 16 列表内边距 + 24 首组头 + 36 次组头 + 40 行 ×5。
	demoWidthDIP  = panelWidth
	demoHeightDIP = 332
	// demoCaptionH 是画布底部字幕栏的高度（DIP），含 1 DIP 分隔线。
	demoCaptionH = 46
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
		query:    ui.NewSignal(""),
		model:    ui.NewSignalFunc(palette.Model{}, modelEqual),
		sel:      ui.NewSignal(""),
		auto:     ui.NewSignalFunc(map[string]autoState{}, maps.Equal),
		handles:  map[string]*runner.Handle{},
		settings: config.Settings{Commands: cmds, GroupOrder: order},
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
	say("快捷键打开面板，命令按分组排列", 45)
	// 2. 标了自动执行的命令自己开始跑。
	caption = "设为自动执行的命令，面板一打开就执行"
	auto = map[string]autoState{demoAutoCommandID: {Loading: true}}
	hold(45)
	// 3. 结果落在行内，可点开复制全文。
	caption = "结果留在行内，点一下复制全文"
	auto = map[string]autoState{demoAutoCommandID: {Text: "已清理 1.2 GB", Full: "已清理 1.2 GB"}}
	hold(60)
	// 4. 按名称筛：中文名里的英文片段也命中，命中区间高亮。
	say("输入名称即筛选，中文名里的英文片段也匹配", 12)
	text("xcode", 6)
	hold(45)
	// 5. 拼音首字母跨分组命中。
	backspace(4)
	say("拼音首字母也能搜，输入 qx 筛出两条", 15)
	text("qx", 7)
	hold(45)
	// 6. 键盘导航。
	say("上下方向键选行，回车执行，⌘1 到 ⌘9 直达前九条", 12)
	row = 1
	hold(45)
	row = 0
	hold(15)
	// 7. 清空回到全部命令。
	backspace(4)
	say("清空搜索回到全部命令", 30)
	// 8. 没有匹配时的空态。
	say("没有匹配时显示空态和清空入口", 12)
	text("zzz", 6)
	hold(45)
	backspace(4)
	// 9. 待命。
	say("回车执行，Esc 收起面板", 60)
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

// demoComposition 组装合成：真实面板视图 + 按帧号推进的剧本 + 底部字幕。
// 面板高度固定成 demoHeightDIP，多出来的画布高度给字幕栏，面板本身不被压扁。
func demoComposition(a *app, script []demoFrame) render.Composition {
	caption := ui.NewSignal("")
	return render.Composition{
		Width:  demoWidthDIP * demoScale,
		Height: (demoHeightDIP + demoCaptionH) * demoScale,
		Scale:  demoScale,
		FPS:    demoFPS,
		Frames: len(script),
		// 背景用面板底色：圆角外侧与面板同色，深浅色下都不留白边或黑角。
		Background: colPanelSurface,
		View: func(f render.Frame) {
			ui.WatchFunc(func() int { return f.Index() }, func(cur, _ int) {
				if cur >= 0 && cur < len(script) {
					applyDemoFrame(a, script[cur])
					caption.Set(script[cur].caption)
				}
			}, func(x, y int) bool { return x == y })
			ui.Column().Style(demoFill).Children(func() {
				ui.Column().Style(demoPanelBox).Children(func() {
					a.view()
				})
				ui.Row().Style(demoCaptionRule)
				ui.Row().Style(demoCaptionBar).Children(func() {
					ui.Text(func() string { return caption.Get() }).Style(demoCaptionText)
				})
			})
		},
	}
}

var (
	demoFill        = s.Of(s.Width(s.Fill))
	demoPanelBox    = s.Of(s.Width(s.Fill), s.Height(demoHeightDIP))
	demoCaptionRule = s.Of(s.Width(s.Fill), s.Height(1), s.Background(colLine))
	demoCaptionBar  = s.Of(s.Width(s.Fill), s.Height(demoCaptionH-1), s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.Background(colPanelSurface))
	demoCaptionText = s.Of(s.FontSize(13), s.SingleLine(true), s.TextColor(colText))
)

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
