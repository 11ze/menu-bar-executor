#!/usr/bin/env bash
# 渲染 README 用的演示动图。
#
# 画面来自 app 的真实面板视图（app.view），由 app/demo_test.go 里的
# TestRenderDemo 逐帧出图后编码成 mp4，不是录屏。改完界面重跑本脚本即可。
#
#   ./scripts/render-demo.sh          # 只出 mp4（临时文件，放 /tmp）
#   ./scripts/render-demo.sh --gif    # 再把 GIF 写进 assets/demo.gif（需要 ffmpeg）
#
# README 引用的 assets/demo.gif 要跟着源码一起提交；mp4 是中间产物，不入库。
set -euo pipefail

source "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/lib/help.sh"
case "${1:-}" in
  -h | --help)
    print_help "$0"
    exit 0
    ;;
esac

root=$(cd "$(dirname "$0")/.." && pwd)
out=${MBE_DEMO_OUT:-/tmp/mbe-demo/menubar-executor-demo.mp4}
mkdir -p "$(dirname "$out")"
rm -f "$out"

cd "$root/app"
MBE_DEMO=1 MBE_DEMO_OUT="$out" go test -run '^TestRenderDemo$' -count=1 -timeout 20m -v .

echo
ls -lh "$out"

if [ "${1:-}" = "--gif" ]; then
	if ! command -v ffmpeg >/dev/null 2>&1; then
		echo "没有 ffmpeg，跳过 GIF" >&2
		exit 1
	fi
	gif=${MBE_DEMO_GIF:-$root/assets/demo.gif}
	mkdir -p "$(dirname "$gif")"
	rm -f "$gif"
	# mp4 的采样表按 VFR 去重，帧时长之和比容器时长长；gif 编码器按帧时长
	# 计时，直接转会慢约 10%。这里显式按 ffprobe 的时长裁一刀。
	dur=$(ffprobe -v error -show_entries format=duration -of default=nw=1 "$out" | cut -d= -f2)
	# fps 取 20：GIF 的帧延迟以 1/100 秒为单位，20fps 正好 5cs，不累积误差。
	# 宽度缩到 1016px：保留 README 阅读所需的清晰度，同时把多幕总览 GIF 体积压在合理范围。
	# 抖动用 bayer 3：界面多为平涂色块，整片抖动（full）只会把文字边缘撒满噪点、体积翻倍；
	# 但背景是整幅渐变，256 色只够十来个色阶，不抖就是肉眼可见的条带。bayer 3 只在色阶
	# 交界撒最轻的网纹，平涂和文字边缘用调色板里的对应色，不受影响。
	# 调色板按帧间差分统计，静态区域颜色稳定。
	ffmpeg -v error -y -i "$out" \
		-vf "fps=20,scale=1016:-1:flags=lanczos,split[a][b];[a]palettegen=stats_mode=diff[p];[b][p]paletteuse=dither=bayer:bayer_scale=3" \
		-fps_mode passthrough -t "$dur" -loop 0 "$gif"
	ls -lh "$gif"
fi
