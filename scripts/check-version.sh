#!/usr/bin/env bash
# 校验 app/mygo.json 的版本与最近 git tag 一致。
#
# 版本号只写在 app/mygo.json 一处（updater 清单与 tag 都从它来）。发版时
# tag 与版本漂移，更新检查就会一直提示「有新版」。CI 里用 --require-tag，
# 让浅克隆或缺 tag 变成失败而不是悄悄跳过。
#
#   ./scripts/check-version.sh                # 本地：没有 tag 就跳过
#   ./scripts/check-version.sh --require-tag  # CI：没有 tag 直接失败
set -euo pipefail

source "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/lib/help.sh"
case "${1:-}" in
  -h | --help)
    print_help "$0"
    exit 0
    ;;
esac

root=$(cd "$(dirname "$0")/.." && pwd)
require_tag=0
[ "${1:-}" = "--require-tag" ] && require_tag=1

version=$(sed -n 's/.*"version": *"\([^"]*\)".*/\1/p' "$root/app/mygo.json" | head -1)
if [ -z "$version" ]; then
	echo "读不到 app/mygo.json 的 version" >&2
	exit 1
fi

tag=$(git -C "$root" describe --tags --abbrev=0 2>/dev/null || true)
if [ -z "$tag" ]; then
	if [ "$require_tag" = 1 ]; then
		echo "找不到 tag：需要完整历史（actions/checkout 的 fetch-depth: 0）" >&2
		exit 1
	fi
	echo "没有 tag，跳过版本校验（mygo.json 是 ${version}）" >&2
	exit 0
fi

if [ "v$version" != "$tag" ]; then
	echo "版本漂移：app/mygo.json 是 ${version}，最近 tag 是 $tag" >&2
	echo "发版时把 app/mygo.json 的 version 改到与新 tag 一致，用 ./scripts/release.sh。" >&2
	exit 1
fi
echo "版本与 tag 一致：$tag"
