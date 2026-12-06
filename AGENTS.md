# MenuBarExecutor

macOS 菜单栏命令执行器（Swift 5.9+ / SwiftUI + AppKit，XcodeGen 管理）。

## 构建与校验

- 修改 `project.yml` 或增删源文件后先执行 `xcodegen generate`。
- 必须指定 `-derivedDataPath /tmp/menu-bar-executor-build`（项目在 iCloud 目录，默认路径会因扩展属性导致签名失败）：
  - 构建：`xcodebuild -project menu-bar-executor.xcodeproj -scheme MenuBarExecutor -derivedDataPath /tmp/menu-bar-executor-build build`
  - 测试：`xcodebuild test -project menu-bar-executor.xcodeproj -scheme MenuBarExecutorTests -destination 'platform=macOS' -derivedDataPath /tmp/menu-bar-executor-build`
  - 静态检查：`./scripts/lint.sh`

## 界面原型

- `site/index.html` 是唯一界面原型源；修改视觉或交互时与原生实现双向同步，必要时优先稳定原生控件并更新原型。
