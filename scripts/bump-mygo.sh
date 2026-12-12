#!/usr/bin/env bash
# 把 mygo 升到指定版本，并改齐所有固定版本号的位置。
#
#   ./scripts/bump-mygo.sh                # 自动找最新的 v1.0.0-beta.N
#   ./scripts/bump-mygo.sh 1.0.0-beta.11  # 指定版本
#
# 只改文件，不提交、不推送；改完由调用方跑 ./scripts/check.sh 判定。
# 定时任务在 .github/workflows/bump-mygo.yml，本地手动升级也用这个脚本。
set -euo pipefail

source "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/lib/help.sh"
case "${1:-}" in
  -h | --help)
    print_help "$0"
    exit 0
    ;;
esac

root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"

# 当前版本只从 go.mod 取：那是唯一权威来源。
current=$(sed -n 's/.*egoist\/mygo v\([^ ]*\).*/\1/p' app/go.mod | head -1)
if [ -z "${current}" ]; then
	echo "读不到 app/go.mod 里的 mygo 版本" >&2
	exit 1
fi

target="${1:-}"
if [ -z "${target}" ]; then
	# 不能用 @latest：mygo 只发 prerelease，@latest 会解析到 v0.x 稳定版，等于降级。
	# sort 按第四段数字排，避开 macOS 自带 sort 没有 -V 的问题。
	target=$(go list -m -versions github.com/egoist/mygo |
		tr ' ' '\n' | grep -E '^v1\.0\.0-beta\.[0-9]+$' |
		sort -t. -k4 -n | tail -1 | sed 's/^v//')
fi

if [ -z "${target}" ]; then
	echo "查不到 mygo 的候选版本" >&2
	exit 1
fi
if [ "${target}" = "${current}" ]; then
	echo "已是最新（${current}），无需升级"
	exit 0
fi
echo "mygo ${current} -> ${target}"

# go.mod 与 go.sum 交给 go get；它同时会补齐新增的间接依赖。
(cd app && go get "github.com/egoist/mygo@v${target}" >/dev/null)

# 先确认 workflow 文件没写死版本号：GITHUB_TOKEN 没有 workflows 作用域，
# 带这类改动的 push 会被服务端拒。所以它们必须从 app/go.mod 推导版本。
pinned=$(git grep -lF -e "${current}" -- '.github/workflows/*.yml' '.github/workflows/*.yaml' || true)
if [ -n "${pinned}" ]; then
	echo "这些 workflow 写死了 mygo 版本，自动升级推不动它们：" >&2
	echo "${pinned}" >&2
	echo "改成从 app/go.mod 推导，参考 release.yml 的 Install mygo。" >&2
	exit 1
fi

# 其余位置是文档、脚本里的 install 命令，纯文本替换。
# 范围与 tooling_test.go 的扫描范围对齐：只碰版本库里这几个文本类型，
# 不碰 Release/ 里的历史 .app 包。
# 用 while read + 进程替换：macOS 自带的 bash 3.2 没有 mapfile。
count=0
while IFS= read -r f; do
	echo "  改 ${f}"
	perl -pi -e "s/\Q${current}\E/${target}/g" "${f}"
	count=$((count + 1))
done < <(git grep -lF -e "${current}" -- '*.md' '*.sh' '*.json' 'go.mod' ':!.github/workflows' || true)
if [ "${count}" -eq 0 ]; then
	echo "没找到要改的版本号，扫描规则大概失效了" >&2
	exit 1
fi

echo "改完。下一步：./scripts/check.sh"
