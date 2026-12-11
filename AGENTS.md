# MenuBarExecutor

用 Go 和 mygo 写的 macOS 菜单栏命令执行器，源码在 `app/`。

## 构建、运行与校验

- 校验跑 `./scripts/check.sh`，CI 跑同一条，步骤都在脚本里。Go 与 mygo 的版本只在 `app/go.mod` 里定，别处写版本号要与它一致，`app/tooling_test.go` 会拦。
- 构建并安装用 `./scripts/build-and-run.sh`，加 `--panel` 启动后直接打开命令面板。脚本会结束正在运行的实例，未保存的编辑会丢失。
- 只构建不安装用 `cd app && mygo build -o /tmp/mbe-build`。

## mygo 升级

- `./scripts/bump-mygo.sh` 把 mygo 升到最新的 `v1.0.0-beta.N`（也可指定版本）：`go.mod`、`go.sum` 和文档、脚本里的 install 命令一次改齐。只用这个脚本，别手改单处。
- `.github/workflows/bump-mygo.yml` 每周一自动跑：`./scripts/check.sh` 绿就开 PR 并直接 squash 合并，红了不动 `main`。手动重跑用 workflow_dispatch。
- 自动合并的门禁只有 `check.sh`，界面与交互的变化它看不见。介意就合并后跑一遍 `./scripts/check-demo.sh`。
- 脚本会硬失败并点名 `.github/workflows/` 里写死版本的文件：`GITHUB_TOKEN` 没有 workflows 作用域，带 workflow 改动的 push 服务端会拒。所以 workflow 只从 `app/go.mod` 推导 mygo 版本（见 `release.yml` 的 Install mygo）。
- 仓库设置里要留着 "Allow GitHub Actions to create and approve pull requests"，否则机器人建不了 PR，Merge 步会红。

## 演示动图

- 动图是构建产物。改了视觉或交互就重跑 `./scripts/render-demo.sh --gif` 并提交 `assets/demo.gif`，不要手工录屏，也不要另写一套演示界面。
- 提交前跑 `./scripts/check-demo.sh` 做字节比对。帧率、裁剪这些渲染参数都在脚本里，别在别处重实现。这个检查只在本地跑，不进 CI。

## 发布

- 发版跑 `./scripts/release.sh`：先按提交定版本（破坏性变更加主版本，否则有 `feat` 加次版本，再否则加修订号），然后改两处版本号、跑 `./scripts/check.sh`、重出 `assets/demo.gif`、提交、打 tag、推送一次做完。`--no-push` 只到本地，`--dry-run` 只看计划，`--skip-demo` 不重出动图，`--patch` / `--minor` / `--major` 手动覆盖判定。
- 手动流程只在脚本坏掉时走：改 `app/mygo.json` 的 `version` 和 `app/update.go` 的 `appVersion`（`app/version_test.go` 钉住两处），再打 `v<version>` tag 推送。tag 由 `scripts/check-version.sh` 校对，`--require-tag` 只在 release workflow 用。
- Release 建好就对外可见：推 tag 即发布，动手前用 `--dry-run` 看计划。

## 约定

- mygo 是 prerelease，升级走 `./scripts/bump-mygo.sh`（见「mygo 升级」），别手改单处版本号。
- 脚本里 `$var` 紧邻中文或全角标点要写成 `${var}`，清理型 `trap ... EXIT` 要带 `status=$?` 把退出码传出去。这两条由 `app/tooling_test.go` 盯着。
