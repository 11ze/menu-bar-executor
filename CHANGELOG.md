# 更新日志

每节标题就是版本号，`## <版本>` 下的内容会原样显示在客户端更新窗口里。
`./scripts/release.sh` 发版时按上个 tag 以来的提交自动补一节。

## 1.13.1 (2026-12-14)

- refactor(scripts): build-and-run 只试跑，不再装进 ~/Applications
- fix(library): 命令列表拖拽能重排，跨组拖拽连带换组

## 1.13.0 (2026-12-13)

- feat(ui): 重设计命令面板并统一命令库窗口视觉与分组菜单

## 1.12.1 (2026-12-12)

- fix(ci): 补上 mygo CLI 安装，修掉 check.sh 卡在 mygo vet
- refactor: 去掉托盘菜单的「重置面板尺寸」，检查更新不带省略号

## 1.12.0 (2026-12-12)

- chore(ci): setup-go 升到 v6，消掉 node20 弃用警告
- feat: 检查更新改用 mygo 原生自更新
- fix(panel): 关面板后在窗口隐藏之后恢复输入法，选中行不再露强调色边
- feat(panel): 面板改用 mygo 原生窗口状态，可改尺寸并记住位置
- feat(library): 命令库的结果提示改用 toast，头部只留应用名
- chore(tooling): 脚本自答 --help，文档只留检查抓不到的规则

## 1.11.2

- 命令跑在自己的会话里，不再被终端停住
- 面板点行的留白处也能执行命令
- 升到 mygo v1.0.0-beta.11，每周自动升级

## 1.11.1

- 修复发版脚本在 UTF-8 环境下出错

## 1.11.0

- 界面改成 Go + mygo 原生实现，取代 Swift 版
- 分架构出包，推 tag 自动发布 Release
- 演示动图改成真实面板渲染
