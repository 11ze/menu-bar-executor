# MenuBarExecutor

用 Go 和 mygo 写的 macOS 菜单栏命令执行器，源码在 `app/`。

## 校验与构建

- 校验只跑 `./scripts/check.sh`，CI 跑同一条。
- 装到本机用 `./scripts/build-and-run.sh`，加 `--panel` 启动后直接开面板。它会结束在跑的实例，未保存的编辑会丢失。

## mygo 升级

- 只跑 `./scripts/bump-mygo.sh` 升级，别手改单处版本号。
- `.github/workflows/bump-mygo.yml` 每周一自动跑，`check.sh` 绿就自动合并。`check.sh` 看不出界面变化，介意就合并后跑 `./scripts/check-demo.sh`。
- 仓库设置要留着 "Allow GitHub Actions to create and approve pull requests"，否则 Merge 步会红。

## 演示动图

- 动图是构建产物。改了视觉或交互就重跑 `./scripts/render-demo.sh --gif` 并提交 `assets/demo.gif`，不要手工录屏或另写演示界面。
- 提交前跑 `./scripts/check-demo.sh` 比对字节，这条只在本地，不进 CI。渲染参数都在脚本里，别在别处重写。

## 发布

- 发版跑 `./scripts/release.sh`。版本规则和 flag 看 `--help`，运行时会打印判定理由。
- 推 tag 即发布，Release 建好就对外可见，没有回头路。动手前先 `--dry-run`。
- 手动流程只在脚本坏掉时走：改 `app/mygo.json` 的 `version` 和 `app/update.go` 的 `appVersion`，再打 `v<version>` tag 推送。
