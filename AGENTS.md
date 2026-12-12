# MenuBarExecutor

用 Go 和 mygo 写的 macOS 菜单栏命令执行器，源码在 `app/`。

校验只跑 `./scripts/check.sh`。脚本的用法、flag 和副作用都写在脚本头注释里，
跑 `./scripts/<名字>.sh --help` 就看得见；改脚本改注释，别在文档里复述一遍。

## 界面

- 有原生用原生：框架（mygo/ui）已经提供的控件和系统能力直接用，不要自己画。
  自绘只在框架确实没有时用，并在注释里写清为什么不给框架做。

## 自动化检查碰不到的

- 仓库设置要留着 “Allow GitHub Actions to create and approve pull requests”，
  否则升 mygo 的自动合并会红。
- 推 tag 即发布，没有回头路：发版先跑 `./scripts/release.sh --dry-run` 看清计划。
- 更新密钥成对换：`app/mygo.json` 的 `updates.publicKey` 与仓库 Secret
  `MYGO_UPDATER_PRIVATE_KEY`，漏一处已装的版本就收不到更新。
- 改了视觉或交互，重跑 `./scripts/render-demo.sh --gif` 并提交 `assets/demo.gif`。
