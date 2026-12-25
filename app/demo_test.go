package main

// 演示视频的渲染入口：把应用真实的面板视图（app.view）与主窗口视图（settingsUI.body）
// 放进 mygo 的 render.Composition，按剧本逐帧切换场景与状态，编码成 mp4。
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
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/plugins/render"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"menubar-executor/internal/config"
	"menubar-executor/internal/history"
	"menubar-executor/internal/library"
	"menubar-executor/internal/palette"
	"menubar-executor/internal/runner"
)

const (
	demoFPS = 30
	// demoScale 是每个 DIP 的像素数，与 Retina 上真实界面一致。
	demoScale = 2
	// 舞台尺寸宽取产品默认 1080（避免历史详情状态药丸被挤成省略号），
	// 高取 760（让设置页三张卡片一屏完整显示，不被截断）。
	demoStageW = 1080
	demoStageH = 760
	// 画布四周留背景和阴影余量，顶部放步骤条，底部放字幕与细进度条。
	demoPadX     = 28
	demoTopBarH  = 44
	demoCaptionH = 52
	// demoPanelH 是面板首启动的默认高度，等于全量命令列表下 panelHeightFor 的结果。
	demoPanelH    = 332
	demoWidthDIP  = demoStageW + demoPadX*2
	demoHeightDIP = demoTopBarH + demoStageH + demoCaptionH
	// 卡片圆角与产品窗口一致，投影才跟着圆角走。
	demoPanelRadius = 16
	// 转场帧数。
	demoIntroFadeOut     = 6
	demoPaletteFadeIn    = 6
	demoWindowFadeFrames = 6
	demoCaptionFade      = 2
	demoEndingFadeOut    = 10
	demoProgressH        = 4
)

type demoScene uint8

const (
	sceneIntro demoScene = iota
	scenePalette
	sceneLibrary
	sceneHistory
	sceneSettings
	sceneOutro
)

func (sc demoScene) stepLabel() string {
	switch sc {
	case scenePalette:
		return "1 命令面板"
	case sceneLibrary:
		return "2 命令库"
	case sceneHistory:
		return "3 执行历史"
	case sceneSettings:
		return "4 设置"
	default:
		return ""
	}
}

func (sc demoScene) isFeature() bool {
	return sc == scenePalette || sc == sceneLibrary || sc == sceneHistory || sc == sceneSettings
}

var demoStepScenes = []demoScene{scenePalette, sceneLibrary, sceneHistory, sceneSettings}

// 剧本里用到的命令与历史记录 ID。
const (
	demoGitStatusID   = "9C1D2A70-1111-4E4B-9E0C-000000000001"
	demoGitPullID     = "9C1D2A70-1111-4E4B-9E0C-000000000002"
	demoAutoCommandID = "9C1D2A70-1111-4E4B-9E0C-000000000003"
	demoPortID        = "9C1D2A70-1111-4E4B-9E0C-000000000004"
	demoRestartID     = "9C1D2A70-1111-4E4B-9E0C-000000000005"

	demoHistoryID1 = "H0000000-1111-4E4B-9E0C-000000000001"
	demoHistoryID2 = "H0000000-1111-4E4B-9E0C-000000000002"
	demoHistoryID3 = "H0000000-1111-4E4B-9E0C-000000000003"
)

func demoAppIcon() (ui.ImageSource, error) {
	raw, err := os.ReadFile(filepath.Join("resources", "icon.png"))
	if err != nil {
		return nil, err
	}
	return ui.DecodeImage(raw)
}

// demoCommands 是演示用的配置：两个分组五条命令，取值贴近真实用法。
func demoCommands() ([]config.Command, []string) {
	git, sys := "Git", "系统"
	repoDir := "~/workspace/menu-bar-executor"
	return []config.Command{
		{ID: demoGitStatusID, Name: "查看改动", Command: "git status -sb", WorkingDirectory: &repoDir, Notification: true, Group: &git},
		{ID: demoGitPullID, Name: "拉取最新代码", Command: "git pull --rebase", WorkingDirectory: &repoDir, Notification: true, Group: &git},
		{ID: demoAutoCommandID, Name: "清理 Xcode 缓存", Command: "rm -rf ~/Library/Developer/Xcode/DerivedData", Notification: true, Group: &sys, AutoExecute: true},
		{ID: demoPortID, Name: "查看端口占用", Command: "lsof -iTCP -sTCP:LISTEN -P", Notification: true, Group: &sys},
		{ID: demoRestartID, Name: "重启菜单栏", Command: "killall MenuBarExecutor", Notification: true, Group: &sys, DirectExecution: true},
	}, []string{git, sys}
}

func demoHistoryRecords() []history.Record {
	now := time.Now()
	return []history.Record{
		{
			ID:               demoHistoryID1,
			CommandName:      "查看改动",
			CommandText:      "git status -sb",
			WorkingDirectory: "~/workspace/menu-bar-executor",
			ExecutedAt:       history.FormatISO8601(now.Add(-5 * time.Minute)),
			Success:          true,
			Output:           "## main...origin/main\n M app/main.go\n M README.md",
		},
		{
			ID:               demoHistoryID2,
			CommandName:      "拉取最新代码",
			CommandText:      "git pull --rebase",
			WorkingDirectory: "~/workspace/menu-bar-executor",
			ExecutedAt:       history.FormatISO8601(now.Add(-18 * time.Minute)),
			Success:          false,
			Failure:          "退出码 1",
			Output:           "error: cannot pull with rebase: You have unstaged changes.",
		},
		{
			ID:          demoHistoryID3,
			CommandName: "查看端口占用",
			CommandText: "lsof -iTCP -sTCP:LISTEN -P",
			ExecutedAt:  history.FormatISO8601(now.Add(-42 * time.Minute)),
			Success:     true,
			Output:      "node    4812 dev  22u  IPv4  TCP *:3000 (LISTEN)",
		},
	}
}

// demoApp 造一个只有信号、没有窗口的 app：view 需要的东西全在这里。
func demoApp() *app {
	cmds, order := demoCommands()
	a := &app{
		sys:          defaultSysDeps(),
		settingsPath: "~/.config/menu-bar-executor/settings.json",
		query:        ui.NewSignal(""),
		model:        ui.NewSignalFunc(palette.Model{}, modelEqual),
		sel:          ui.NewSignal(""),
		auto:         ui.NewSignalFunc(map[string]autoState{}, maps.Equal),
		handles:      map[string]*runner.Handle{},
		store:        config.NewStore("", config.Settings{Commands: cmds, GroupOrder: order}),
	}
	a.rebuild()
	return a
}

// demoSettingsUI 直接初始化主窗口所需的全部信号，跳过 newSettingsUI 与 build()，
// 避免在离线渲染期间读取本机快捷键、系统输入法列表或创建原生窗口。
func demoSettingsUI(a *app) *settingsUI {
	inputNames := []string{"不切换", "ABC", "简体拼音"}
	inputIDs := map[string]string{
		"不切换":  "",
		"ABC":  "com.apple.keylayout.ABC",
		"简体拼音": "com.apple.inputmethod.SCIM.ITABC",
	}
	records := demoHistoryRecords()
	su := &settingsUI{
		a:                a,
		state:            library.New(a.store.Current()),
		running:          ui.NewSignal(false),
		rev:              ui.NewSignal(0),
		launchAtLogin:    ui.NewSignal(true),
		autoCheck:        ui.NewSignal(true),
		autoDownload:     ui.NewSignal(false),
		shortcutKey:      ui.NewSignal(parseAccelerator("Alt+Space")),
		inputSource:      ui.NewSignal("ABC"),
		inputNames:       inputNames,
		inputIDs:         inputIDs,
		route:            ui.NewSignal(library.AllRoute()),
		selCmd:           ui.NewSignal(demoAutoCommandID),
		listQ:            ui.NewSignal(""),
		histSel:          ui.NewSignal(records[0].ID),
		records:          ui.NewSignalFunc(records, slices.Equal),
		groups:           ui.NewSignalFunc([]string(nil), nil),
		groupVisible:     map[string]*ui.Signal[bool]{},
		ungroupedVisible: ui.NewSignal(true),
	}
	su.rebuildCardsFromState()
	su.syncGroups()
	return su
}

// demoFrame 是一帧的状态：当前场景、命令面板状态、主窗口路由与选中项、底部字幕。
type demoFrame struct {
	scene   demoScene
	query   string
	row     int
	auto    map[string]autoState
	route   library.Route
	selCmd  string
	histSel string
	caption string
}

// demoScript 把片头 + 四幕功能 + 片尾留白展开成逐帧状态（405 帧 / 13.5s @ 30fps）。
func demoScript() []demoFrame {
	var (
		out     []demoFrame
		scene   = sceneIntro
		query   string
		row     int
		auto    map[string]autoState
		route   = library.AllRoute()
		selCmd  = demoAutoCommandID
		histSel = demoHistoryID1
		caption string
	)
	hold := func(n int) {
		for range n {
			out = append(out, demoFrame{
				scene:   scene,
				query:   query,
				row:     row,
				auto:    auto,
				route:   route,
				selCmd:  selCmd,
				histSel: histSel,
				caption: caption,
			})
		}
	}
	say := func(text string, n int) {
		caption = text
		hold(n)
	}
	text := func(str string, perChar int) {
		for _, r := range str {
			query += string(r)
			hold(perChar)
		}
	}

	// 0. 片头封面：清楚交代视频起点（36 帧 / 1.2s）。
	scene = sceneIntro
	caption = ""
	hold(36)

	// 1. 命令面板：自动执行结果落在行内，再演示拼音首字母筛选（120 帧 / 4.0s）。
	scene = scenePalette
	caption = "全局快捷键呼出，自动执行结果留在行内"
	auto = map[string]autoState{demoAutoCommandID: {Loading: true}}
	hold(20)
	auto = map[string]autoState{demoAutoCommandID: {Text: "已清理 1.2 GB", Full: "已清理 1.2 GB"}}
	hold(36)
	say("支持中英文与拼音首字母筛选", 10)
	text("qx", 6)
	hold(42)

	// 2. 命令库：分组管理与检查器编辑（84 帧 / 2.8s）。
	scene = sceneLibrary
	route = library.AllRoute()
	selCmd = demoAutoCommandID
	say("分组管理命令，可配工作目录与自动执行", 44)
	selCmd = demoGitStatusID
	hold(40)

	// 3. 执行历史：成功输出与失败原因（78 帧 / 2.6s）。
	scene = sceneHistory
	route = library.HistoryRoute()
	histSel = demoHistoryID1
	say("记录每次执行输出，支持复制与重跑", 40)
	histSel = demoHistoryID2
	hold(38)

	// 4. 偏好设置：快捷键、输入法、自动更新与备份（72 帧 / 2.4s，尾段整体淡出）。
	scene = sceneSettings
	route = library.SettingsRoute()
	say("自定义快捷键、输入法、自动更新与备份", 72)

	// 5. 片尾留白停顿：循环回片头前留出明确呼吸间隔（15 帧 / 0.5s）。
	scene = sceneOutro
	caption = ""
	hold(15)
	return out
}

// applyDemoFrame 把一帧的剧本写进面板或主窗口信号，仅在值变化时写入。
func applyDemoFrame(a *app, su *settingsUI, f demoFrame) {
	if f.scene == scenePalette {
		if a.query.Peek() != f.query {
			a.query.Set(f.query)
			a.rebuild()
		}
		if f.auto != nil {
			a.auto.Set(f.auto)
		}
		cur := a.model.Peek()
		m := cur.UpdatingSelectedIndex(demoRowIndex(cur, f.row))
		if !modelEqual(cur, m) {
			a.model.Set(m)
		}
		key := selectedKey(m)
		if a.sel.Peek() != key {
			a.sel.Set(key)
		}
		if a.list != nil && m.SelectedIndex >= 0 {
			a.list.ScrollTo(m.SelectedIndex, 0)
		}
		return
	}
	if f.scene == sceneIntro || f.scene == sceneOutro {
		return
	}
	if su.route.Peek() != f.route {
		su.route.Set(f.route)
	}
	if su.selCmd.Peek() != f.selCmd {
		su.selCmd.Set(f.selCmd)
	}
	if su.histSel.Peek() != f.histSel {
		su.histSel.Set(f.histSel)
	}
}

// demoRowIndex 把「第几条命令」换成列表里的绝对下标。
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

type demoTimeline struct {
	introAlpha    []float32
	mainAlpha     []float32
	topBarAlpha   []float32
	capAlpha      []float32
	progress      []float32
	progressAlpha []float32
}

func computeDemoTimeline(script []demoFrame) demoTimeline {
	n := len(script)
	tl := demoTimeline{
		introAlpha:    make([]float32, n),
		mainAlpha:     make([]float32, n),
		topBarAlpha:   make([]float32, n),
		capAlpha:      make([]float32, n),
		progress:      make([]float32, n),
		progressAlpha: make([]float32, n),
	}

	introEnd := -1
	paletteStart := -1
	libraryStart := -1
	settingsEnd := -1
	for i, f := range script {
		switch f.scene {
		case sceneIntro:
			introEnd = i
		case scenePalette:
			if paletteStart < 0 {
				paletteStart = i
			}
		case sceneLibrary:
			if libraryStart < 0 {
				libraryStart = i
			}
		case sceneSettings:
			settingsEnd = i
		}
	}

	capStart := 0
	for i, f := range script {
		if i > 0 && f.caption != script[i-1].caption {
			capStart = i
		}

		// 结束淡出系数：在 sceneSettings 最后 demoEndingFadeOut 帧从 1 线性降到 0。
		endFactor := float32(1)
		if settingsEnd >= 0 && i > settingsEnd-demoEndingFadeOut && i <= settingsEnd {
			endFactor = float32(settingsEnd-i) / float32(demoEndingFadeOut)
		} else if settingsEnd >= 0 && i > settingsEnd {
			endFactor = 0
		}

		if f.scene == sceneIntro {
			a := float32(1)
			if introEnd >= 0 && i > introEnd-demoIntroFadeOut {
				a = float32(introEnd-i) / float32(demoIntroFadeOut)
			}
			tl.introAlpha[i] = a
		}

		if f.scene.isFeature() {
			main := float32(1)
			top := float32(1)
			if f.scene == scenePalette && paletteStart >= 0 && i-paletteStart < demoPaletteFadeIn {
				fadeIn := float32(i-paletteStart+1) / float32(demoPaletteFadeIn)
				main = fadeIn
				top = fadeIn
			}
			if f.scene == sceneLibrary && libraryStart >= 0 && i-libraryStart < demoWindowFadeFrames {
				main = float32(i-libraryStart+1) / float32(demoWindowFadeFrames)
			}
			tl.mainAlpha[i] = min(main, endFactor)
			tl.topBarAlpha[i] = min(top, endFactor)
			capIn := min(float32(i-capStart+1)/float32(demoCaptionFade), 1)
			tl.capAlpha[i] = min(capIn, endFactor)
		}

		if settingsEnd > 0 {
			p := float32(i) / float32(settingsEnd)
			if p > 1 {
				p = 1
			}
			tl.progress[i] = p
		}
		tl.progressAlpha[i] = endFactor
	}
	return tl
}

func demoTrafficLights() {
	colors := []s.Color{
		s.RGB(0xff, 0x5f, 0x57),
		s.RGB(0xfe, 0xbc, 0x2e),
		s.RGB(0x28, 0xc8, 0x40),
	}
	// 直径 12pt、中心落在 trafficLightTop+trafficLightRadius (25pt)，与原生红绿灯对齐。
	ui.Row().Style(s.Of(
		s.Position(s.Absolute),
		s.Left(trafficLightLeft),
		s.Top(trafficLightTop+trafficLightRadius-6),
		s.Direction(s.Horizontal),
		s.Gap(8),
		s.Align(s.Center),
	)).Children(func() {
		for _, c := range colors {
			ui.Box().Style(s.Of(s.Width(12), s.Height(12), s.Radius(6), s.Background(c)))
		}
	})
}

func demoIntroView(icon ui.ImageSource, alpha *ui.Signal[float32]) {
	ui.Column().Style(s.Of(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Align(s.Center), s.Justify(s.Center), s.Gap(18),
		s.Opacity(func() float32 { return alpha.Get() }),
	)).Children(func() {
		ui.Box().Style(s.Of(
			s.Width(88), s.Height(88), s.Radius(20),
			demoCardShadow,
		)).Children(func() {
			ui.Image(func() ui.ImageSource { return icon }).Style(s.Of(s.Width(88), s.Height(88)))
		})
		ui.Text("MenuBarExecutor").Style(s.Of(
			s.FontSize(28), s.FontWeight(700), s.SingleLine(true),
			s.TextColor(s.RGB(0x1c, 0x25, 0x36)),
		))
		ui.Text("把常用 Shell 命令放进 macOS 菜单栏").Style(s.Of(
			s.FontSize(16), s.FontWeight(500), s.SingleLine(true),
			s.TextColor(s.RGB(0x4b, 0x58, 0x70)),
		))
		ui.Box().Style(s.Of(
			s.Padding(6, 16), s.Radius(14),
			s.Background(s.RGBA(0x1f, 0x2a, 0x44, 0.06)),
			s.MarginTop(6),
		)).Children(func() {
			ui.Text("命令面板  ·  命令库  ·  执行历史  ·  设置").Style(s.Of(
				s.FontSize(13), s.FontWeight(500), s.SingleLine(true),
				s.TextColor(s.RGB(0x4e, 0x5d, 0x76)),
			))
		})
	})
}

func demoTopBar(scene *ui.Signal[demoScene], alpha *ui.Signal[float32]) {
	ui.Row().Style(s.Of(demoTopBarStyle, s.Opacity(func() float32 { return alpha.Get() }))).Children(func() {
		ui.Row().Style(demoStepsTrack).Children(func() {
			for _, sc := range demoStepScenes {
				sc := sc
				active := func() bool { return scene.Get() == sc }
				ui.Box().Style(s.Dynamic(func() s.Attr {
					if active() {
						return demoStepPillActive
					}
					return demoStepPill
				})).Children(func() {
					ui.Text(sc.stepLabel()).Style(s.Dynamic(func() s.Attr {
						if active() {
							return demoStepTextActive
						}
						return demoStepText
					}))
				})
			}
		})
	})
}

func demoProgressBar(progress, alpha *ui.Signal[float32]) {
	ui.Box().Style(s.Of(
		s.Position(s.Absolute),
		s.Left(0), s.Bottom(0),
		s.Width(demoWidthDIP), s.Height(demoProgressH),
		s.Background(s.RGBA(0x1f, 0x2a, 0x44, 0.08)),
		s.Opacity(func() float32 { return alpha.Get() }),
	)).Children(func() {
		ui.Box().Style(s.Dynamic(func() s.Attr {
			return s.Of(
				s.Height(demoProgressH),
				s.Width(demoWidthDIP*progress.Get()),
				s.Background(colAccent),
			)
		}))
	})
}

// demoComposition 组装片头 + 四幕总览 + 片尾留白与全局进度条。
func demoComposition(a *app, su *settingsUI, icon ui.ImageSource, script []demoFrame) render.Composition {
	tl := computeDemoTimeline(script)
	introAlpha := ui.NewSignal(tl.introAlpha[0])
	mainAlpha := ui.NewSignal(tl.mainAlpha[0])
	topBarAlpha := ui.NewSignal(tl.topBarAlpha[0])
	capAlpha := ui.NewSignal(tl.capAlpha[0])
	progress := ui.NewSignal(tl.progress[0])
	progressAlpha := ui.NewSignal(tl.progressAlpha[0])
	caption := ui.NewSignal(script[0].caption)
	scene := ui.NewSignal(script[0].scene)
	return render.Composition{
		Width:      demoWidthDIP * demoScale,
		Height:     demoHeightDIP * demoScale,
		Scale:      demoScale,
		FPS:        demoFPS,
		Frames:     len(script),
		Background: demoBackdropEnd,
		View: func(f render.Frame) {
			ui.WatchFunc(func() int { return f.Index() }, func(cur, _ int) {
				if cur >= 0 && cur < len(script) {
					applyDemoFrame(a, su, script[cur])
					scene.Set(script[cur].scene)
					caption.Set(script[cur].caption)
					introAlpha.Set(tl.introAlpha[cur])
					mainAlpha.Set(tl.mainAlpha[cur])
					topBarAlpha.Set(tl.topBarAlpha[cur])
					capAlpha.Set(tl.capAlpha[cur])
					progress.Set(tl.progress[cur])
					progressAlpha.Set(tl.progressAlpha[cur])
				}
			}, func(x, y int) bool { return x == y })
			ui.Box().Style(demoFrameWrap).Children(func() {
				ui.Column().Style(demoRoot).Children(func() {
					demoTopBar(scene, topBarAlpha)
					ui.Box().Style(demoStage).Children(func() {
						ui.Show(func() bool { return scene.Get() == sceneIntro }, func() {
							demoIntroView(icon, introAlpha)
						})
						ui.Show(func() bool { return scene.Get() == scenePalette }, func() {
							ui.Column().Style(s.Of(demoPanelCard, s.Opacity(func() float32 { return mainAlpha.Get() }))).Children(func() {
								ui.Column().Style(demoPanelClip).Children(func() {
									a.view()
								})
							})
						})
						ui.Show(func() bool {
							sc := scene.Get()
							return sc == sceneLibrary || sc == sceneHistory || sc == sceneSettings
						}, func() {
							ui.Box().Style(s.Of(demoWindowCard, s.Opacity(func() float32 { return mainAlpha.Get() }))).Children(func() {
								ui.Column().Style(demoWindowClip).Children(func() {
									su.body()
								})
								demoTrafficLights()
							})
						})
					})
					ui.Row().Style(demoCaptionBar).Children(func() {
						ui.Text(func() string { return caption.Get() }).Style(s.Of(demoCaptionText, s.Opacity(func() float32 { return capAlpha.Get() })))
					})
				})
				demoProgressBar(progress, progressAlpha)
			})
		},
	}
}

var (
	demoBackdropEnd = s.RGB(0xd6, 0xdf, 0xef)
	demoBackdrop    = ui.LinearGradient{From: s.RGB(0xeb, 0xf0, 0xf9), To: demoBackdropEnd, Angle: 180}
	demoFrameWrap   = s.Of(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Background(demoBackdropEnd), ui.GradientFill(demoBackdrop),
	)
	demoRoot = s.Of(
		s.Width(s.Fill), s.Height(s.Fill), s.Direction(s.Vertical),
		s.Padding(0, demoPadX),
	)
	demoTopBarStyle = s.Of(
		s.Width(s.Fill), s.Height(demoTopBarH), s.Direction(s.Horizontal),
		s.Align(s.Center), s.Justify(s.Center),
	)
	demoStepsTrack = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(4),
		s.Padding(3), s.Radius(14),
		s.Background(s.RGBA(0x1f, 0x2a, 0x44, 0.06)),
	)
	demoStepPill = s.Of(
		s.Padding(3, 12), s.Radius(11),
		s.Align(s.Center), s.Justify(s.Center),
	)
	demoStepPillActive = s.Of(
		demoStepPill,
		s.Background(s.RGB(0xff, 0xff, 0xff)),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: s.RGBA(0x0f, 0x1b, 0x33, 0.12)}),
	)
	demoStepText = s.Of(
		s.FontSize(12), s.FontWeight(500), s.SingleLine(true),
		s.TextColor(s.RGB(0x55, 0x62, 0x78)),
	)
	demoStepTextActive = s.Of(
		s.FontSize(12), s.FontWeight(600), s.SingleLine(true),
		s.TextColor(s.RGB(0x1c, 0x25, 0x36)),
	)
	demoStage = s.Of(
		s.Width(demoStageW), s.Height(demoStageH),
		s.Align(s.Center), s.Justify(s.Center),
	)
	demoCardShadow = s.Shadow(
		s.BoxShadow{Y: 16, Blur: 32, Spread: -6, Color: s.RGBA(0x0f, 0x1b, 0x33, 0.22)},
		s.BoxShadow{Y: 2, Blur: 5, Color: s.RGBA(0x0f, 0x1b, 0x33, 0.10)},
	)
	demoPanelCard = s.Of(
		s.Width(panelWidth), s.Height(demoPanelH), s.Radius(demoPanelRadius),
		demoCardShadow,
	)
	demoPanelClip = s.Of(
		s.Width(s.Fill), s.Height(s.Fill), s.Radius(demoPanelRadius),
		s.Overflow(s.Clip),
	)
	demoWindowCard = s.Of(
		s.Width(demoStageW), s.Height(demoStageH), s.Radius(demoPanelRadius),
		demoCardShadow,
	)
	demoWindowClip = s.Of(
		s.Width(s.Fill), s.Height(s.Fill), s.Radius(demoPanelRadius),
		s.Overflow(s.Clip), s.Background(colSurface),
	)
	demoCaptionBar = s.Of(
		s.Width(s.Fill), s.Height(demoCaptionH), s.Direction(s.Horizontal),
		s.Align(s.Center), s.Justify(s.Center),
	)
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

func TestDemoScriptCoversAllScenes(t *testing.T) {
	script := demoScript()
	if len(script) == 0 {
		t.Fatal("demoScript() 返回空剧本")
	}

	wantOrder := []demoScene{sceneIntro, scenePalette, sceneLibrary, sceneHistory, sceneSettings, sceneOutro}
	var seen []demoScene
	counts := map[demoScene]int{}
	for i, f := range script {
		if f.scene.isFeature() && f.caption == "" {
			t.Fatalf("第 %d 帧功能幕字幕为空", i)
		}
		counts[f.scene]++
		if len(seen) == 0 || seen[len(seen)-1] != f.scene {
			seen = append(seen, f.scene)
		}
	}
	if len(seen) != len(wantOrder) {
		t.Fatalf("场景顺序 = %v，想要 %v", seen, wantOrder)
	}
	for i, w := range wantOrder {
		if seen[i] != w {
			t.Fatalf("场景顺序 = %v，想要 %v", seen, wantOrder)
		}
		if counts[w] <= 0 {
			t.Fatalf("场景 %v 帧数为 0", w)
		}
	}

	tl := computeDemoTimeline(script)
	last := len(script) - 1
	if tl.introAlpha[0] != 1 {
		t.Fatalf("第 0 帧片头不透明度 = %v，想要 1", tl.introAlpha[0])
	}
	if tl.mainAlpha[last] != 0 || tl.topBarAlpha[last] != 0 || tl.capAlpha[last] != 0 || tl.progressAlpha[last] != 0 {
		t.Fatalf("尾帧应全部淡出，got main=%v top=%v cap=%v progress=%v",
			tl.mainAlpha[last], tl.topBarAlpha[last], tl.capAlpha[last], tl.progressAlpha[last])
	}

	if _, err := demoAppIcon(); err != nil {
		t.Fatalf("demoAppIcon() 解码失败: %v", err)
	}

	a := demoApp()
	if !strings.HasPrefix(a.settingsPath, "~/.config/") || strings.Contains(a.settingsPath, "/Users/") {
		t.Fatalf("settingsPath 未脱敏: %q", a.settingsPath)
	}

	su := demoSettingsUI(a)
	if su.route == nil || su.cardsSig == nil || su.groups == nil || su.rev == nil ||
		su.running == nil || su.launchAtLogin == nil || su.autoCheck == nil ||
		su.autoDownload == nil || su.shortcutKey == nil || su.inputSource == nil ||
		su.records == nil || su.histSel == nil {
		t.Fatal("demoSettingsUI 存在未初始化的必需信号")
	}
	if su.shortcutKey.Peek().Accelerator() == "" {
		t.Fatal("demoSettingsUI shortcutKey 未解析出有效快捷键")
	}
	if len(su.records.Peek()) < 2 {
		t.Fatalf("demoSettingsUI 历史记录至少 2 条（成功+失败），got %d", len(su.records.Peek()))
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
	icon, err := demoAppIcon()
	if err != nil {
		t.Fatalf("加载演示图标: %v", err)
	}
	a := demoApp()
	su := demoSettingsUI(a)
	script := demoScript()
	comp := demoComposition(a, su, icon, script)
	start := time.Now()
	err = render.Video(context.Background(), comp, out, render.Options{
		// 视图跨帧保存状态（a/su 的信号），只能单 worker 顺序渲染。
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
