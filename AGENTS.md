# MenuBarExecutor

macOS 菜单栏命令执行器（Go 1.27.3 + [mygo](https://github.com/egoist/mygo)，源码在 `app/`）。

## 构建与校验

- 需要 Go 1.27.3（版本由 `app/go.mod` 固定）和 mygo v1.0.0-beta.10。
- 构建并安装：`./scripts/build-and-run.sh`（`--panel` 启动后直接打开命令面板）。
  - 先输出到 `/tmp/mbe-build`，再替换 `~/Applications/MenuBarExecutor.app`，避免 iCloud 目录的扩展属性影响签名。
  - 脚本会结束正在运行的实例，未保存的编辑会丢失。
- 只构建不安装：`cd app && mygo build -o /tmp/mbe-build`，产物在 `/tmp/mbe-build/darwin-arm64/MenuBarExecutor.app`。
- 校验：`cd app && go vet ./... && go test ./...`，格式检查 `gofmt -l .`。

## 界面原型

- `site/index.html` 是唯一界面原型源；修改视觉或交互时与 Go 实现双向同步，必要时优先稳定原生控件并更新原型。
- `site/` 由 `.github/workflows/pages.yml` 部署至 GitHub Pages。
