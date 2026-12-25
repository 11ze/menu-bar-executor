# MenuBarExecutor

把常用 Shell 命令放进 macOS 菜单栏。按快捷键呼出，搜名字回车执行。

[下载最新版](https://github.com/11ze/menu-bar-executor/releases/latest)

## 演示

![MenuBarExecutor 演示：命令面板拼音搜索与自动执行、命令库分组编辑、执行历史与偏好设置](assets/demo.gif)

## 能做什么

- 搜名字，上下键选，`⌘1` 到 `⌘9` 直接执行前九项。
- 面板打开时可自动跑一条指定命令，结果在行内查看和复制。
- 命令分组、工作目录、执行历史。
- 应用内检查更新：下载、验签、重启安装，自动检查可关。
- 配置导入导出 JSON。
- 跟随系统深浅色，面板尺寸拖动后记住。

## 安装

需要 macOS 14.0 或更新。

1. 从 [Releases](https://github.com/11ze/menu-bar-executor/releases/latest) 下载对应芯片的 dmg：Apple Silicon 选 `arm64`，Intel 选 `amd64`。
2. 打开镜像，把 `MenuBarExecutor.app` 拖进「应用程序」。
3. 签名是 adhoc，没有公证，首次打开会被系统拦下。到「系统设置 › 隐私与安全性」点「仍要打开」。

装好只在菜单栏显示图标，不进 Dock。

## 先录一个呼出键

程序没有默认呼出键，不录面板打不开。

右键菜单栏图标 › 设置（窗口未打开时落在「全部命令」）› 左侧栏「设置」›「呼出与输入」›「全局快捷键」，按下组合键。

左键点图标呼出面板，右键弹菜单：

| 菜单项 | 菜单里的键 |
| --- | --- |
| 设置 | `⌘,` |
| 执行历史 | `⌘H` |
| 检查更新 | 无 |
| 退出 | `⌘Q` |

这几个键只在菜单打开时有效，呼出面板用你录的那个。

后台每 24 小时查一次更新，启动后不久先查。有新版会打开更新窗口，下载验签后重启装好。设置 ›「启动、通知与更新」里能关掉自动检查，也能打开自动下载。

## 配置与卸载

`~/.config/menu-bar-executor/` 下有三个文件：`settings.json` 存设置与命令库，`history.json` 存历史，`shortcut.json` 存呼出键。删掉这个目录就回到初始状态。卸载先删应用，再删这个目录。

## 从源码构建

需要 Go 1.27.3（`app/go.mod` 固定）和 [mygo](https://github.com/egoist/mygo) v1.0.0-beta.14。

```bash
go install github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.14
git clone https://github.com/11ze/menu-bar-executor.git
cd menu-bar-executor
./scripts/build-and-run.sh          # 构建到 /tmp/mbe-build 直接启动，不安装
./scripts/build-and-run.sh --panel  # 启动后直接打开命令面板
```

这条命令只做本地试跑，不往 `/Applications` 或 `~/Applications` 装任何东西；日常使用请装 dmg 里的版本。同一个 bundle id 只能有一个实例，脚本会先结束正在运行的 MenuBarExecutor（包括 `/Applications` 里的日常版本），未保存的编辑会丢失，试跑完回日常版要自己重新打开它。本机出发布包与自更新文件，用 `./scripts/package.sh`，要签名私钥，细节跑 `./scripts/package.sh --help`。

改动后跑 `./scripts/check.sh`，CI 跑同一条。

## 许可证

[MIT](LICENSE)
