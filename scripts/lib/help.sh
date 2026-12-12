#!/usr/bin/env bash
# 打印脚本开头的注释块，当作 --help 的输出。被 scripts/ 下的入口脚本 source。
#
# 为什么要有这个：用法、flag、副作用以前在 AGENTS.md 里各抄一遍，改脚本忘改
# 文档就给出错指令。现在脚本头注释是唯一出处，agent 直接跑 `./scripts/x.sh --help`，
# tooling_test.go 的 TestEveryScriptAnswersHelp 保证每个入口脚本都答得上来。
#
# 用法（在入口脚本里，紧跟 set -euo pipefail）：
#   source "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/lib/help.sh"
#   case "${1:-}" in -h | --help) print_help "$0"; exit 0 ;; esac

print_help() {
	awk 'NR > 1 && /^#/ { sub(/^# ?/, ""); print; next } NR > 1 { exit }' "$1"
}
