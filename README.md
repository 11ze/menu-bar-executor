# MenuBarExecutor

把常用 Shell 命令放进 macOS 菜单栏。按快捷键打开面板，输入名称，回车执行。

[下载](https://github.com/11ze/menu-bar-executor/releases/latest) · [交互原型](https://11ze.github.io/menu-bar-executor/)

- 按名称搜索命令，支持键盘导航与 `⌘1` 至 `⌘9` 执行。
- 打开面板时自动执行指定命令，行内查看与复制结果。
- 命令分组、工作目录、执行历史与 JSON 配置导入导出。
- 原生深浅色界面，可调整并保存面板尺寸。

macOS 14.0+ · Go + mygo

## 安装

1. 从 [Releases](https://github.com/11ze/menu-bar-executor/releases/latest) 下载并解压，将 `MenuBarExecutor.app` 拖入应用程序文件夹。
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

交互演示页在 [`site/`](site/index.html)，由 `.github/workflows/pages.yml` 自动部署至 GitHub Pages。

## 发布

目前只在本机构建，不上传：

```bash
cd app
mygo build -o /tmp/mbe-build
```

## 许可证

[MIT](LICENSE)
