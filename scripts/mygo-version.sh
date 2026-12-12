#!/usr/bin/env bash
# 打印 app/go.mod 里钉的 mygo 版本，带 v 前缀（go install 要的就是这个形状）。
#
# 三个地方都要装同一版 mygo CLI：本地/CI 的 check.sh（跑 mygo vet）、
# release.yml、bump-mygo.yml。版本解析只留这一处，别处再抄一遍就会抄出
# 「1.0.0-beta.11」这种少个 v、go install 直接拒收的版本。
set -euo pipefail

source "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/lib/help.sh"
case "${1:-}" in
  -h | --help)
    print_help "$0"
    exit 0
    ;;
esac

root=$(cd "$(dirname "$0")/.." && pwd)
version=$(sed -n 's|.*egoist/mygo v\([^ ]*\).*|v\1|p' "$root/app/go.mod" | head -1)
if [ -z "$version" ]; then
	echo "无法从 $root/app/go.mod 读出 mygo 版本" >&2
	exit 1
fi
echo "$version"
