# MenuBarExecutor 开发说明

macOS 菜单栏命令执行器，Go 和 mygo 实现。用户说明见根 README，这里只写开发要知道的。

## 构建

- 需要 macOS 14.0 起。Go 和 mygo 版本只在 `app/go.mod` 里定，装 CLI 用 `go install github.com/egoist/mygo/cmd/mygo@<app/go.mod 里的版本>`。
- 仓库根跑 `./scripts/build-and-run.sh`，加 `--panel` 直接开面板。它会结束在跑的实例，未保存的编辑会丢失。
- 先构建到 `/tmp` 再替换 `~/Applications`，避开 iCloud 扩展属性影响签名。手动构建 `cd app && mygo build -o /tmp/mbe-build`，产物在 `/tmp/mbe-build/darwin-<arch>/MenuBarExecutor.app`。

## 校验

```sh
./scripts/check.sh                                       # 与 CI 同一条，配置目录指到临时目录
cd app && MBE_CONFIG_DIR=/tmp/mbe-golden go test ./...   # 只跑测试，不碰真实配置
```

`MBE_CONFIG_DIR` 换一个配置目录，测试和灰度都用它，默认 `~/.config/menu-bar-executor`。它同时接管 mygo 的用户数据目录，所以 updater 插件的 `updater.json`（更新偏好）也落在里面，不会写 `~/Library/Application Support/MenuBarExecutor`。

## 与旧版的差异

早期 Swift 版已删除，行为以代码和测试为准。下面几条是有意的，不要按旧版改回去。

- 无淡入动画。⌘N 徽标只在按住 ⌘ 时显示（`ui.Show` 里读 `ui.Current().Modifiers()`），因为 view body 只跑一次，直接 `if` 会停在首帧。
- 没有 hover 弹层，试跑在检查器底栏，结果是带复制按钮的原生弹窗。
- 分组标题有下边线并滚动吸附。搜索跟随侧栏范围。× 清空与重开都清空搜索，这也是新版行为。

## 仍需实机确认

- 通知点击回调仍需实机确认。`update:` 和 `history:` 前缀的路由已实现。
- 快捷键录制的点按交互、输入源切换只在单测层面验证过。
