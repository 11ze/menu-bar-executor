# MenuBarExecutor

macOS 菜单栏命令执行器（Go 1.27.3 + [mygo](https://github.com/egoist/mygo)，源码在 `app/`）。

## 构建与校验

- 需要 Go 1.27.3（版本由 `app/go.mod` 固定）和 mygo v1.0.0-beta.10。
- 构建并安装：`./scripts/build-and-run.sh`（`--panel` 启动后直接打开命令面板）。
  - 先输出到 `/tmp/mbe-build`，再替换 `~/Applications/MenuBarExecutor.app`，避免 iCloud 目录的扩展属性影响签名。
  - 脚本会结束正在运行的实例，未保存的编辑会丢失。
- 只构建不安装：`cd app && mygo build -o /tmp/mbe-build`，产物在 `/tmp/mbe-build/darwin-arm64/MenuBarExecutor.app`。
- 校验：`cd app && go vet ./... && go test ./...`，格式检查 `gofmt -l .`。

## 演示动图

- `app/demo_test.go` 用真实面板视图（`a.view()`）按剧本逐帧渲染演示，由 `./scripts/render-demo.sh` 出 mp4（`/tmp/mbe-demo/`，不入库），`--gif` 再转成 `assets/demo.gif` 写进仓库，README 引用它。
- 动图是构建产物：改了视觉或交互就重跑 `--gif` 并提交 `assets/demo.gif`，不要手工录屏，也不要另写一套演示界面。
- GIF 的帧率取 25（帧延迟 4cs 整数），并用 `-t $(ffprobe 容器时长)` 裁一刀：mp4 是 VFR 去重，帧时长之和比容器时长长，不裁会慢约 10%。
