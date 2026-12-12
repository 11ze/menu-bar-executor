#!/usr/bin/env bash
# 本地与 CI 共用的唯一校验入口：格式、go vet、mygo vet（原生 UI 检查）、测试。
#
# 文档只说「跑 ./scripts/check.sh」，不复述这几步。CI 也调这个脚本，
# 两边不会漂移。
set -euo pipefail

source "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/lib/help.sh"
case "${1:-}" in
  -h | --help)
    print_help "$0"
    exit 0
    ;;
esac

root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root/app"

unformatted=$(gofmt -l . || true)
if [ -n "$unformatted" ]; then
	echo "格式不对，先跑 gofmt -w：" >&2
	echo "$unformatted" >&2
	exit 1
fi

go vet ./...

# mygo 自己在 go vet 之外还查原生 UI 的写法（uivet），所以要有 CLI。
# 版本必须跟 app/go.mod 一致：CI 从 go.mod 推导着装，本地用 go install 装。
mygo_bin=$(command -v mygo || true)
if [ -z "$mygo_bin" ]; then
	mygo_bin="$(go env GOPATH)/bin/mygo"
fi
if [ ! -x "$mygo_bin" ]; then
	version=$(../scripts/mygo-version.sh 2>/dev/null || echo latest)
	echo "找不到 mygo CLI。装一个：go install github.com/egoist/mygo/cmd/mygo@${version}" >&2
	exit 1
fi
"$mygo_bin" vet .

# 测试会读写配置目录，指到临时目录，别碰 ~/.config/menu-bar-executor。
export MBE_CONFIG_DIR="${MBE_CONFIG_DIR:-${TMPDIR:-/tmp}/mbe-check}"
rm -rf "$MBE_CONFIG_DIR"
go test ./... -count=1

echo "check ok"
