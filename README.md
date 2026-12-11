# MenuBarExecutor

把常用 Shell 命令放进 macOS 菜单栏。按快捷键打开面板，输入名称，回车执行。

[下载](https://github.com/11ze/menu-bar-executor/releases/latest)

- 按名称搜索命令，支持键盘导航与 `⌘1` 至 `⌘9` 执行。
- 打开面板时自动执行指定命令，行内查看与复制结果。
- 命令分组、工作目录、执行历史与 JSON 配置导入导出。
- 原生深浅色界面，可调整并保存面板尺寸。

macOS 14.0+ · Go + mygo

## 演示

![面板演示](assets/demo.gif)

动图是构建产物：`app/demo_test.go` 用面板自己的视图（`a.view()`）逐帧驱动搜索、选中与自动执行，由 mygo 的 `render` 插件出 mp4，再用 ffmpeg 转成 `assets/demo.gif`。没有第二套演示界面，也没有手工录屏。

```bash
./scripts/render-demo.sh         # → /tmp/mbe-demo/menubar-executor-demo.mp4（1280×712，30fps，19.6 秒）
./scripts/render-demo.sh --gif   # 再转成 assets/demo.gif（1280×712，25fps，约 0.7 MB）
```

改了界面就重跑 `--gif`，提交更新后的 `assets/demo.gif`，动图跟着源码走。`MBE_DEMO_OUT` 换 mp4 输出位置，`MBE_DEMO_GIF` 换 GIF 输出位置。mp4 是中间产物，不入库。渲染是确定性的，所以提交前可以直接比对：

```bash
./scripts/check-demo.sh   # 渲染到临时目录，和 assets/demo.gif 做字节比对，不改仓库文件
```

对不上说明动图过期了，重跑一次 `--gif` 再提交。

## 安装

1. 从 [Releases](https://github.com/11ze/menu-bar-executor/releases/latest) 按芯片下载并解压：Apple Silicon 用 `MenuBarExecutor-<版本>-arm64.zip`，Intel 用 `MenuBarExecutor-<版本>-amd64.zip`（芯片型号看「关于本机」）。把 `MenuBarExecutor.app` 拖入应用程序文件夹。
2. 打开应用。若被系统拦截，在系统设置的“隐私与安全性”中允许打开。

## 从源码构建

需要 macOS 14+、Go 1.27.3（版本由 `app/go.mod` 固定）和 [mygo](https://github.com/egoist/mygo) v1.0.0-beta.10。

```bash
go install github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.10
git clone https://github.com/11ze/menu-bar-executor.git
cd menu-bar-executor
./scripts/build-and-run.sh          # 构建、安装到 ~/Applications 并启动
./scripts/build-and-run.sh --panel  # 同上，启动后直接打开命令面板
```

构建先停掉在跑的实例（`SIGTERM → SIGINT → SIGKILL` 逐级结束，未保存的编辑会丢失），再输出到 `/tmp/mbe-build`、替换 `~/Applications/MenuBarExecutor.app`，避免 iCloud 同步目录的扩展属性影响签名。为省掉打包时间，脚本构建时加了 `-skip-dmg`，不生成 dmg；参数送到应用后脚本即退出；旧版本备份在 `/tmp/MenuBarExecutor.app.bak`，构建失败时会自动把旧版本重新拉起来。

手动构建与测试：

```bash
cd app
mygo build -o /tmp/mbe-build
open /tmp/mbe-build/darwin-arm64/MenuBarExecutor.app

go vet ./...
go test ./...
```
构建产物在 `/tmp/mbe-build`，演示动图的重出方式见上一节。

## 发布

```bash
./scripts/release.sh        # 自动定版本，回车接受
```

一条命令做完：改 `app/mygo.json` 与 `app/update.go` 的版本号 → 跑 `./scripts/check.sh` → 重出 `assets/demo.gif` → 提交 → 打 `v<版本>` tag → 推送 main 与 tag。推送触发 `.github/workflows/release.yml`，在 macOS runner 上出 `MenuBarExecutor-<版本>-arm64.zip` 与 `-amd64.zip`，每个都过 `lipo` 验架构、`codesign --verify --deep --strict` 验签名，解压后再验一遍，然后挂到同名 Release。

Release 默认建成 **draft**——去 Releases 页点 Publish 才对外可见（draft 对应用内的更新检查不可见）。要对旧 tag 重跑，用 Actions 里的 `Release` → Run workflow 填 tag。

版本号按提交自动定，三条按顺序判：有破坏性变更（标题写成 `type!:` / `type(scope)!:`，或正文里有 `BREAKING CHANGE:`）就加主版本（`1.10.2` → `2.0.0`）；否则有 `feat` 就加次版本（→ `1.11.0`）；再否则加修订号（→ `1.10.3`）。结论先打印出来问一句，回车接受。

拆开用：`--no-push` 只做到本地提交与 tag，`--dry-run` 只打印计划，`--skip-demo` 不重出动图，`--patch` / `--minor` / `--major` 手动覆盖判定，`./scripts/release.sh 1.11.0` 直接指定版本。只想在本机出包（不上传）用 `./scripts/package.sh`。

签名仍是 adhoc（没有公证），首次打开要走系统设置的「隐私与安全性」放行。

## 许可证

[MIT](LICENSE)
