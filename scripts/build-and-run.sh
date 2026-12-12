#!/usr/bin/env bash
# 构建 MenuBarExecutor：先停掉在跑的实例，再构建、安装到 ~/Applications 并启动。
# 启动成功、参数送到应用后脚本即退出，不在终端里常驻。
# 用法：
#   ./scripts/build-and-run.sh            # 启动后打开设置窗口
#   ./scripts/build-and-run.sh --panel    # 启动后打开命令面板
set -euo pipefail

source "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/lib/help.sh"
case "${1:-}" in
  -h | --help)
    print_help "$0"
    exit 0
    ;;
esac

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
APP_DIR="$ROOT/app"
BUILD_DIR="/tmp/mbe-build"
TARGET="$HOME/Applications/MenuBarExecutor.app"
BACKUP="/tmp/MenuBarExecutor.app.bak"
BIN_NAME="MenuBarExecutor"
APP_NAME="MenuBarExecutor"
BUNDLE_ID="com.wangze.menu-bar-executor"
BIN="$TARGET/Contents/MacOS/$BIN_NAME"
# 任意路径下的实例都算旧实例：~/Applications、/tmp/mbe-build、仓库里的构建产物。
APP_PATTERN="/$BIN_NAME.app/Contents/MacOS/$BIN_NAME"

MODE="--settings"
if [[ "${1:-}" == "--panel" ]]; then
  MODE="--toggle"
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
  echo "找不到 mygo。先运行：go install github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.11" >&2
  exit 1
fi

case "$(uname -m)" in
  arm64) BUILD_TRIPLE="darwin-arm64" ;;
  *) BUILD_TRIPLE="darwin-amd64" ;;
esac

running() {
  pgrep -f "$APP_PATTERN" >/dev/null 2>&1
}

# 结束旧实例：SIGTERM（托盘态实例直接退出）→ SIGINT（带窗口的实例会取消 SIGTERM）→ SIGKILL。
# 返回 0 表示已经没有任何实例在跑。
stop_running() {
  if ! running; then
    return 0
  fi
  echo "==> 停止运行中的 MenuBarExecutor"
  local sig tries
  for sig in TERM INT KILL; do
    if [[ "$sig" == "KILL" ]]; then
      tries=8 # 强杀后 0.4 秒必须消失
    else
      tries=16
    fi
    pkill -"$sig" -f "$APP_PATTERN" 2>/dev/null || true
    for _ in $(seq 1 "$tries"); do
      running || return 0
      sleep 0.05
    done
  done
  if running; then
    return 1
  fi
  return 0
}

# 停掉旧实例后如果构建失败，就把旧版本重新拉起来，别让应用停在"被脚本杀掉"的状态。
RESTORE=0
abort() {
  echo "$1" >&2
  if [[ "$RESTORE" == "1" && -d "$TARGET" ]]; then
    echo "==> 恢复旧版本运行" >&2
    open "$TARGET" >/dev/null 2>&1 || true
  fi
  exit 1
}

# 先停旧实例：它会占着 ~/Applications 里的 bundle 和单实例锁，留着会影响安装和新实例启动。
if running; then
  if ! stop_running; then
    echo "错误：MenuBarExecutor 进程杀不掉，先手动结束再重试" >&2
    exit 1
  fi
  RESTORE=1
fi

echo "==> 构建到 $BUILD_DIR"
rm -rf "$BUILD_DIR"
# -skip-dmg：日常构建不需要磁盘镜像，省掉约 4 秒的 dmg 打包。
if ! (cd "$APP_DIR" && "$MYGO" build -skip-dmg -o "$BUILD_DIR"); then
  abort "构建失败"
fi

NEW_APP="$BUILD_DIR/$BUILD_TRIPLE/$BIN_NAME.app"
if [[ ! -d "$NEW_APP" ]]; then
  abort "构建失败：找不到 $NEW_APP"
fi
echo "==> 校验签名"
if ! codesign --verify --deep --strict "$NEW_APP"; then
  abort "签名校验失败"
fi

# 安装前再确认一次：构建期间可能又有人把应用打开。
if running; then
  if ! stop_running; then
    abort "错误：MenuBarExecutor 进程杀不掉，先手动结束再重试"
  fi
  RESTORE=1
fi

if [[ -d "$TARGET" ]]; then
  echo "==> 备份旧版本到 $BACKUP"
  rm -rf "$BACKUP"
  mv "$TARGET" "$BACKUP"
fi

echo "==> 安装到 $TARGET"
if ! mv "$NEW_APP" "$TARGET"; then
  # 安装失败时把备份放回去，再让 abort 把旧版本拉起来。
  if [[ ! -d "$TARGET" && -d "$BACKUP" ]]; then
    mv "$BACKUP" "$TARGET" || true
  fi
  abort "安装失败：$TARGET"
fi
# 新版本已经就位，之后失败就不该再拉起旧版本了。
RESTORE=0

# 第二实例通过这个 socket 把参数交给第一实例（mygo 的单实例机制）。
# 旧实例已退出，残留的 socket 文件会让"就绪"判断失真，先清掉。
instance_socket() {
  local key dir fallback="/tmp"
  # mygo 的单实例路径：<目录>/mygo-<uid>-<sha256(标识+名称) 前 12 位>.sock
  key="$(printf '%s\n%s' "$BUNDLE_ID" "$APP_NAME" | shasum -a 256 | cut -c1-12)"
  for dir in "${XDG_RUNTIME_DIR:-}" "${TMPDIR:-}" "$fallback"; do
    [[ -n "$dir" ]] || continue
    dir="${dir%/}"
    # Unix socket 路径上限约 100 字节，"mygo-<uid>-<12>.sock" 约 27 字节。
    if [[ ${#dir} -lt 70 ]]; then
      printf '%s' "$dir/mygo-$(id -u)-$key.sock"
      return 0
    fi
  done
  return 1
}

SOCK="$(instance_socket || true)"
if [[ -n "$SOCK" ]]; then
  rm -f "$SOCK"
fi

echo "==> 启动"
open "$TARGET"

# 等第一实例建好单实例 socket：ready 之后再发参数，否则第二实例会自己抢锁常驻。
ready() {
  [[ -S "$SOCK" ]] && running
}

if [[ -n "$SOCK" ]]; then
  for _ in $(seq 1 160); do
    ready && break
    sleep 0.05
  done
fi

if ! running; then
  abort "启动失败：$TARGET 没有运行"
fi

# 把参数交给第一实例。转发成功的进程会立刻退出；万一它抢到了锁自己跑起来，
# 就限时收掉，避免脚本挂在这条命令上。
send_mode() {
  "$BIN" "$MODE" >/dev/null 2>&1 &
  local pid=$!
  for _ in $(seq 1 60); do
    kill -0 "$pid" 2>/dev/null || { wait "$pid" 2>/dev/null || true; return 0; }
    sleep 0.05
  done
  kill "$pid" 2>/dev/null || true
  wait "$pid" 2>/dev/null || true
  return 1
}

if ! ready; then
  echo "警告：没等到 MenuBarExecutor 的单实例通道就绪，改用重试方式发参数" >&2
fi

for _ in 1 2 3; do
  if send_mode; then
    echo "完成：${TARGET}（${MODE}）"
    exit 0
  fi
  sleep 0.2
done

echo "完成：${TARGET}（应用已启动，但 $MODE 没送到，请手动打开）" >&2
