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
- 校验动图有没有跟上源码：`./scripts/check-demo.sh`，把 gif 渲染到临时目录与 `assets/demo.gif` 做字节比对，不动仓库文件。渲染是确定性的，但换 ffmpeg 版本结果就变，所以这个检查只在本地跑，不进 CI。

## 图标

- 应用图标取 `app/resources/icon.png`（1024×1024，与 `assets/icons/AppIcon.png` 同一张图）。mygo 构建时自动转成 `AppIcon.icns`、写 `CFBundleIconFile` 并随包签名，不需要额外的 Python 脚本。
- 换图标就替换这张 png，同时更新 `assets/icons/` 下的母版。

## 版本与发布

- 版本三处一致：git tag `v<version>`、`app/mygo.json` 的 `version`、`app/update.go` 的 `appVersion`。`mygo.json` 与 `update.go` 由 `app/version_test.go` 钉住；tag 与 `mygo.json` 由 `./scripts/check-version.sh` 比对，`--require-tag` 要在拿到 tag 的场合用（release workflow 里）。`ci.yml` 只跑分支、看不到 tag 推送，那里不比 tag，否则版本一 bump 就误报。
- 发布包分架构：`./scripts/package.sh` 出 `dist/MenuBarExecutor-<version>-arm64.zip` 与 `-amd64.zip`（`MBE_DIST_DIR` 换输出目录，`./scripts/package.sh arm64` 只出其中一个）。不再出 universal。
- 脚本逐个用 `lipo` 验架构（Go 的 amd64 在 `lipo` 里叫 `x86_64`）、`codesign --verify --deep --strict` 验签名，打包解压后再验一遍。
- 自动出包：推 `v*` tag 触发 `.github/workflows/release.yml`，在 macOS runner 上出两个架构的 zip 并挂到同名 Release。Release 默认建成 draft，要人工点 Publish 才对用户可见（draft 对应用内更新检查不可见）；Release 已存在则 `--clobber` 覆盖资产；`workflow_dispatch` 填 tag 可对旧版本重跑。
- 本机出包仍可用 `./scripts/package.sh`（只写 `dist/`，不上传）。
- `CFBundleVersion` 默认跟随 `version`；要改成递增序号就在 `app/mygo.json` 的 `macos.infoPlist.CFBundleVersion` 写死，该键会覆盖默认值。
