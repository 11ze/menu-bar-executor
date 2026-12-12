# MenuBarExecutor

用 Go 和 mygo 写的 macOS 菜单栏命令执行器，源码在 `app/`。

## 校验与构建

- 校验只跑 `./scripts/check.sh`，CI 跑同一条。脚本里有 `mygo vet`（原生 UI 检查），所以要先装 mygo CLI：`go install github.com/egoist/mygo/cmd/mygo@<app/go.mod 里的版本>`；没装脚本会报错并给出这条命令。
- 装到本机用 `./scripts/build-and-run.sh`，加 `--panel` 启动后直接开面板。它会结束在跑的实例，未保存的编辑会丢失。

## 界面

- 有原生用原生：框架（mygo/ui）已经提供的控件和系统能力就直接用，不要自己画。
  开关用 `ui.Switch(on, label)`，窗口几何用 `WindowOptions.StateKey`，
  红绿灯用 `TitleBarHidden` + `TrafficLightPosition` 保留原生按钮。
- 自绘只用于框架确实没有的东西，并且要在注释里写清为什么不给框架做。
  `ui.SwitchBase` 这类「无外观底座」留给必须换外观的场景。

## mygo 升级

- 只跑 `./scripts/bump-mygo.sh` 升级，别手改单处版本号。
- `.github/workflows/bump-mygo.yml` 每周一自动跑，`check.sh` 绿就自动合并。`check.sh` 看不出界面变化，介意就合并后跑 `./scripts/check-demo.sh`。
- 仓库设置要留着 "Allow GitHub Actions to create and approve pull requests"，否则 Merge 步会红。

## 演示动图

- 动图是构建产物。改了视觉或交互就重跑 `./scripts/render-demo.sh --gif` 并提交 `assets/demo.gif`，不要手工录屏或另写演示界面。
- 平时不用逐次比对：`check-demo.sh` 的字节比对是本地诊断工具，不进 CI，同一条码在不同 ffmpeg 版本下对不上属正常。发版时 `release.sh` 会自己重渲并 `git add assets/demo.gif`，所以只要保证 `./scripts/render-demo.sh --gif` 能跑通就行。渲染参数都在脚本里，别在别处重写。

## 发布

- 发版跑 `./scripts/release.sh`。版本规则和 flag 看 `--help`，运行时会打印判定理由。
- 推 tag 即发布，Release 建好就对外可见，没有回头路。动手前先 `--dry-run`。
- 手动流程只在脚本坏掉时走：改 `app/mygo.json` 的 `version`，补 `CHANGELOG.md` 的版本段，再打 `v<version>` tag 推送。

## 自更新

- 更新用 mygo 的 `plugins/updater`。公钥在 `app/mygo.json` 的 `updates.publicKey`，私钥是仓库 Secret `MYGO_UPDATER_PRIVATE_KEY`，本机在 `~/Library/Application Support/mygo/update-keys/mygo-update.key`。换密钥两处一起换，否则已装的版本收不到更新。
- `updates.deltas` 保持 0，出 `.delta` 资产会让发布 workflow 失败。
- 发布资产要齐：`menu-bar-executor-<version>-<arch>.dmg`、`menu-bar-executor-<version>-darwin-<arch>.tar.gz` 与 `update-darwin-<arch>.json`，workflow 按每类 2 个核对。清单里的 URL 写死同名归档，改名或漏传等于断掉更新。

## 更新说明

- `CHANGELOG.md` 的 `## <version>` 段是更新窗口文案，也当 Release 说明。发版时 `release.sh` 按上个 tag 以来的提交自动补段；想改措辞就在发版前手写该段，脚本见到会保留。
- 段的版本号必须等于 `app/mygo.json` 的 `version`，缺段 `mygo build` 直接失败。
