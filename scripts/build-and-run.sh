#!/usr/bin/env bash
# 构建 MenuBarExecutor：先输出到 /tmp，再替换 ~/Applications 里的应用并启动。
# 用法：
#   ./scripts/build-and-run.sh            # 启动后打开设置窗口
#   ./scripts/build-and-run.sh --panel    # 启动后打开命令面板
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
APP_DIR="$ROOT/app"
BUILD_DIR="/tmp/mbe-build"
TARGET="$HOME/Applications/MenuBarExecutor.app"
BACKUP="/tmp/MenuBarExecutor.app.bak"
BIN_NAME="MenuBarExecutor"

MODE="settings"
if [[ "${1:-}" == "--panel" ]]; then
  MODE="panel"
elif [[ $# -gt 0 ]]; then
  echo "用法: $0 [--panel]" >&2
  exit 2
fi

# mygo 可能装在 ~/go/bin，不在 PATH 里。
if [[ -n "${MYGO:-}" ]]; then
  :
elif command -v mygo >/dev/null 2>&1; then
  MYGO="$(command -v mygo)"
elif [[ -x "$HOME/go/bin/mygo" ]]; then
  MYGO="$HOME/go/bin/mygo"
else
  echo "找不到 mygo。先运行：go install github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.10" >&2
  exit 1
fi

echo "==> 构建到 $BUILD_DIR"
rm -rf "$BUILD_DIR"
(cd "$APP_DIR" && "$MYGO" build -o "$BUILD_DIR")

NEW_APP="$BUILD_DIR/darwin-arm64/$BIN_NAME.app"
if [[ ! -d "$NEW_APP" ]]; then
  echo "构建失败：找不到 $NEW_APP" >&2
  exit 1
fi
echo "==> 校验签名"
codesign --verify --deep --strict "$NEW_APP"

running() {
  pgrep -f "$TARGET/Contents/MacOS/$BIN_NAME" >/dev/null 2>&1
}

if running; then
  echo "==> 停止运行中的 MenuBarExecutor"
  osascript -e 'tell application id "com.wangze.menu-bar-executor" to quit' >/dev/null 2>&1 || true
  for _ in $(seq 1 20); do
    running || break
    sleep 0.1
  done
  if running; then
    pkill -f "$TARGET/Contents/MacOS/$BIN_NAME" 2>/dev/null || true
    sleep 0.5
  fi
  if running; then
    pkill -9 -f "$TARGET/Contents/MacOS/$BIN_NAME" 2>/dev/null || true
    sleep 0.2
  fi
fi

if [[ -d "$TARGET" ]]; then
  echo "==> 备份旧版本到 $BACKUP"
  rm -rf "$BACKUP"
  mv "$TARGET" "$BACKUP"
fi

echo "==> 安装到 $TARGET"
mv "$NEW_APP" "$TARGET"

echo "==> 启动"
open "$TARGET"
for _ in $(seq 1 30); do
  running || sleep 0.2
  running && break
done
if ! running; then
  echo "启动失败：$TARGET 没有运行" >&2
  exit 1
fi

# 第一实例不解析 --settings，需要等它 ready 后再发第二实例参数。
if [[ "$MODE" == "panel" ]]; then
  "$TARGET/Contents/MacOS/$BIN_NAME" --toggle >/dev/null 2>&1 || true
else
  "$TARGET/Contents/MacOS/$BIN_NAME" --settings >/dev/null 2>&1 || true
fi

echo "完成：$TARGET"
