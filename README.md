# MenuBarExecutor

把常用 Shell 命令放进 macOS 菜单栏。按快捷键打开面板，输入名称，回车执行。

[下载](https://github.com/11ze/menu-bar-executor/releases/latest)

- 按名称搜索命令，支持键盘导航与 `⌘1` 至 `⌘9` 执行。
- 打开面板时自动执行指定命令，行内查看与复制结果。
- 命令分组、工作目录、执行历史与 JSON 配置导入导出。
- 原生深浅色界面，可调整并保存面板尺寸。

## 演示

![面板演示](assets/demo.gif)

动图由 `./scripts/render-demo.sh --gif` 重出。提交前跑 `./scripts/check-demo.sh` 做字节比对，对不上说明动图过期。

## 安装

需要 macOS 14.0+。从 [Releases](https://github.com/11ze/menu-bar-executor/releases/latest) 按芯片下载：Apple Silicon 用 arm64 包，Intel 用 amd64 包。解压后把 `MenuBarExecutor.app` 拖进应用程序文件夹。

签名是 adhoc，没有公证。首次打开若被拦截，去系统设置的「隐私与安全性」放行。

## 从源码构建

需要 Go 1.27.3（`app/go.mod` 固定）和 [mygo](https://github.com/egoist/mygo) v1.0.0-beta.10。

```bash
go install github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.10
git clone https://github.com/11ze/menu-bar-executor.git
cd menu-bar-executor
./scripts/build-and-run.sh          # 构建、装进 ~/Applications 并启动
./scripts/build-and-run.sh --panel  # 启动后直接打开命令面板
```

脚本会先结束正在运行的实例，未保存的编辑会丢失。

只构建不安装用 `cd app && mygo build -o /tmp/mbe-build`。校验跑 `./scripts/check.sh`，它跑 gofmt、`go vet` 和全部测试。

## 发布

```bash
./scripts/release.sh        # 自动定版本，回车接受
```

一条命令做完：定版本号、改 `app/mygo.json` 与 `app/update.go`、跑 `./scripts/check.sh`、重出 `assets/demo.gif`、提交、打 `v<版本>` tag、推送 main 与 tag。

推送触发 `.github/workflows/release.yml`，出 arm64 与 amd64 两个 zip，各自验架构与签名，然后挂到同名 Release。Release 默认是 draft，要去 Releases 页点 Publish 才对用户可见。要对旧 tag 重跑，用 Actions 里的 `Release` 再填 tag。

版本号按提交自动判，三条按顺序：有破坏性变更就加主版本（`1.10.2` 到 `2.0.0`），否则有 `feat` 加次版本（到 `1.11.0`），再否则加修订号（到 `1.10.3`）。破坏性变更指标题写成 `type!:` 或 `type(scope)!:`，或正文里有 `BREAKING CHANGE:`。

拆开用：`--no-push` 只到本地提交与 tag，`--dry-run` 只打印计划，`--skip-demo` 不重出动图，`--patch` / `--minor` / `--major` 手动覆盖判定，`./scripts/release.sh 1.11.0` 直接指定版本。只想在本机出包用 `./scripts/package.sh`。

## 许可证

[MIT](LICENSE)
