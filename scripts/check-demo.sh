#!/usr/bin/env bash
# 检查 assets/demo.gif 与当前代码渲染的结果是否一致。
#
# 演示动图是构建产物：改了界面却没重出 gif，README 就会一直显示旧界面。
# 渲染是确定性的（同一台机器、同一版 ffmpeg），所以可以直接字节比对。
#
#   ./scripts/check-demo.sh                # 比对仓库里的 assets/demo.gif
#   ./scripts/check-demo.sh path/to/x.gif  # 比对指定文件（调试用）
#
# 不一致时按提示重出并提交：
#   ./scripts/render-demo.sh --gif && git add assets/demo.gif
#
# 需要 ffmpeg/ffprobe。不同版本的 ffmpeg 编码结果可能不同，因此这个检查只在
# 本地跑，不进 CI（CI 的 ffmpeg 版本一变就会假红）。
set -euo pipefail

source "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/lib/help.sh"
case "${1:-}" in
  -h | --help)
    print_help "$0"
    exit 0
    ;;
esac

root=$(cd "$(dirname "$0")/.." && pwd)
expected=${1:-$root/assets/demo.gif}

if [ ! -f "$expected" ]; then
	echo "找不到要比对的文件：$expected" >&2
	exit 1
fi
for bin in ffmpeg ffprobe; do
	if ! command -v "$bin" >/dev/null 2>&1; then
		echo "没有 ${bin}。先安装：brew install ffmpeg" >&2
		exit 1
	fi
done

work=$(mktemp -d)
# shellcheck disable=SC2154  # status 在 trap 字符串里赋值，shellcheck 看不到
trap 'status=$?; rm -rf "$work"; exit "$status"' EXIT
actual=$work/demo.gif

echo "==> 渲染演示（输出到临时目录，不动仓库文件）"
if ! MBE_DEMO_OUT="$work/demo.mp4" MBE_DEMO_GIF="$actual" \
	"$root/scripts/render-demo.sh" --gif >"$work/render.log" 2>&1; then
	echo "渲染失败，日志：" >&2
	cat "$work/render.log" >&2
	exit 1
fi

if cmp -s "$expected" "$actual"; then
	echo "一致：${expected}（$(wc -c <"$expected" | tr -d ' ') 字节）"
	exit 0
fi

echo "不一致：" >&2
printf '  仓库里： %s 字节  %s\n' "$(wc -c <"$expected" | tr -d ' ')" "$expected" >&2
printf '  刚渲染： %s 字节  %s\n' "$(wc -c <"$actual" | tr -d ' ')" "$actual" >&2
echo >&2
echo "界面改过就重出并提交：" >&2
echo "  ./scripts/render-demo.sh --gif && git add assets/demo.gif" >&2
echo "没改界面却对不上，多半是 ffmpeg 版本变了，换回旧版本再试。" >&2
exit 1
