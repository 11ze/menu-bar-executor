#!/bin/sh
# 把本地设计系统生成的 tokens.css 同步到站点。
# 只取变量三块（浅色、深色、间距/圆角/动效），字阶工具类不进页面。
set -eu
root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
src="$root/artifacts/menubarexecutor/project/tokens.css"
dst="$root/site/tokens.css"

if [ ! -f "$src" ]; then
  echo "找不到设计系统令牌：$src" >&2
  echo "设计系统是本地 Open Artifact 产物，未纳入版本库；site/tokens.css 已入库，页面不依赖它也能运行。" >&2
  exit 1
fi

awk '/^\.display-18 \{/{exit} {print}' "$src" > "$dst.tmp"
mv "$dst.tmp" "$dst"
echo "已同步 $dst"
