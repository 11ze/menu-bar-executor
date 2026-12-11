#!/usr/bin/env bash
# 本地与 CI 共用的唯一校验入口，跑格式、vet 和测试。
#
# 文档只说「跑 ./scripts/check.sh」，不复述这三步。CI 也调这个脚本，
# 两边不会漂移。
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root/app"

unformatted=$(gofmt -l . || true)
if [ -n "$unformatted" ]; then
	echo "格式不对，先跑 gofmt -w：" >&2
	echo "$unformatted" >&2
	exit 1
fi

go vet ./...

# 测试会读写配置目录，指到临时目录，别碰 ~/.config/menu-bar-executor。
export MBE_CONFIG_DIR="${MBE_CONFIG_DIR:-${TMPDIR:-/tmp}/mbe-check}"
rm -rf "$MBE_CONFIG_DIR"
go test ./... -count=1

echo "check ok"
