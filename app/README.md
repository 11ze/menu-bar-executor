# MenuBarExecutor 开发说明

macOS 菜单栏命令执行器，Go 和 mygo 实现。用户说明见根 README。

构建、校验、发版怎么做，看脚本自己的 `--help`（`./scripts/*.sh --help`）。校验入口只有
`./scripts/check.sh` 一个，CI 调的是同一条。版本号只在 `app/go.mod` 与 `app/mygo.json` 里，
文档不复述数字。

## 配置目录

`MBE_CONFIG_DIR` 换配置目录，测试和灰度都用它，默认 `~/.config/menu-bar-executor`。
它同时接管 mygo 的用户数据目录，所以 updater 插件的 `updater.json`（更新偏好）也落在里面，
不会写 `~/Library/Application Support/MenuBarExecutor`。

## 与旧版的差异

早期 Swift 版已删除，行为以代码和测试为准。下面几条是有意的，不要按旧版改回去。

- 无淡入动画。⌘N 徽标只在按住 ⌘ 时显示（`ui.Show` 里读 `ui.Current().Modifiers()`），因为 view body 只跑一次，直接 `if` 会停在首帧。
- 没有 hover 弹层，试跑在检查器底栏，结果是带复制按钮的原生弹窗。
- 分组标题为纯文字透明标签（不吸附、无下边线），靠组间距与命令行 8pt 缩进区分层级。搜索跟随侧栏范围。× 清空与重开都清空搜索，这也是新版行为。

## 仍需实机确认

通知点击回调、快捷键录制的点按交互、输入源切换只在单测层面验证过。
