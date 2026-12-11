# MenuBarExecutor（mygo 版）

用 Go 和 mygo 写的 macOS 菜单栏命令执行器。早期 Swift 版已删除。与旧版行为不同的地方只写在下面「与旧版的差异」一节，其余行为以代码和测试为准。

## 依赖与构建

- macOS 14 起。Go 与 mygo 的固定版本见 `app/go.mod`。装构建 CLI 用 `go install github.com/egoist/mygo/cmd/mygo@<go.mod 里的版本>`。
- 在仓库根运行 `./scripts/build-and-run.sh`，加 `--panel` 直接开面板。构建先输出到 `/tmp`，再替换 `~/Applications` 里的应用，避免 iCloud 目录的扩展属性影响签名。脚本会结束在跑的实例，未保存的编辑会丢失。
- 手动构建用 `cd app && mygo build -o /tmp/mbe-build`，产物在 `/tmp/mbe-build/darwin-<arch>/MenuBarExecutor.app`。

## 校验

```sh
./scripts/check.sh                            # 仓库根，与 CI 同一条
cd app && go test ./... -count=1              # 只跑测试
MBE_CONFIG_DIR=/tmp/mbe-golden go test ./...  # 指到独立配置目录，不碰真实配置
```

测试覆盖以各包的 `_test.go` 为准，这里不复述。演示动图见仓库根 README。

## 与旧版的差异

- 无淡入动画。⌘N 徽标常显，因为 mygo 没有可靠的修饰键按压监听。
- 没有 hover 弹层查看完整输出。试跑只在检查器底栏，结果是原生弹窗，带复制输出。
- 分组标题有下边线且滚动吸附，旧版无下边线也不吸附。搜索跟随侧栏范围，旧版搜索时一律切全局。搜索框右侧 × 清空、重开自动清空搜索都是新版行为。
- 签名仍是 adhoc，没有公证，首次打开要走系统设置的「隐私与安全性」放行。

## 仍需人工验证

- 通知点击回调本身还没实测（P43）。按 `update:` 和 `history:` 前缀路由的部分已实现。
- 快捷键录制的点按交互、输入源切换都只在单测层面验证过，需实机确认。
