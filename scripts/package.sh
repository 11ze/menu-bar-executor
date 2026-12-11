#!/usr/bin/env bash
# 构建按架构分开的发布包，并逐个复验签名与架构。
#
#   ./scripts/package.sh              # 出 arm64 与 amd64 两个 zip
#   ./scripts/package.sh arm64        # 只出其中一个
#   MBE_DIST_DIR=/tmp/dist ./scripts/package.sh
#
# 产物：<dist>/MenuBarExecutor-<version>-<arch>.zip，dist 默认在仓库根的 dist/。
# 发版走 CI：推 v* tag 由 .github/workflows/release.yml 跑本脚本并挂资产。
# 本机跑只写 dist/，不上传；需要手动上传时用输出末尾打印的 gh 命令。
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
app_dir="$root/app"
version=$(sed -n 's/.*"version": *"\([^"]*\)".*/\1/p' "$app_dir/mygo.json" | head -1)
if [ -z "$version" ]; then
	echo "读不到 app/mygo.json 的 version" >&2
	exit 1
fi

# mygo 可能装在 ~/go/bin，不在 PATH 里。
if [ -n "${MYGO:-}" ]; then
	mygo="$MYGO"
elif command -v mygo >/dev/null 2>&1; then
	mygo=$(command -v mygo)
elif [ -x "$HOME/go/bin/mygo" ]; then
	mygo="$HOME/go/bin/mygo"
else
	echo "找不到 mygo。先运行：go install github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.10" >&2
	exit 1
fi

archs=("$@")
if [ ${#archs[@]} -eq 0 ]; then
	archs=(arm64 amd64)
fi

# lipo 的架构名与 Go 的 GOARCH 不同：逐字比较前先换成 lipo 的叫法。
machine() {
	case "$1" in
	arm64) echo arm64 ;;
	amd64) echo x86_64 ;;
	*)
		echo "未知架构：$1" >&2
		exit 1
		;;
	esac
}

dist=${MBE_DIST_DIR:-$root/dist}
mkdir -p "$dist"
work=$(mktemp -d)
# shellcheck disable=SC2154  # status 在 trap 字符串里赋值，shellcheck 看不到
trap 'status=$?; rm -rf "$work"; exit "$status"' EXIT

for arch in "${archs[@]}"; do
	machine_arch=$(machine "$arch")
	echo "==> 构建 darwin/${arch}（${machine_arch}）"
	(cd "$app_dir" && "$mygo" build -skip-dmg -platform "darwin/$arch" -o "$work/$arch" >/dev/null)
	app="$work/$arch/darwin-$arch/MenuBarExecutor.app"
	if [ ! -d "$app" ]; then
		echo "构建失败：找不到 $app" >&2
		exit 1
	fi

	got=$(lipo -archs "$app/Contents/MacOS/MenuBarExecutor")
	if [ "$got" != "$machine_arch" ]; then
		echo "架构不符：期望 ${machine_arch}，产物是 $got" >&2
		exit 1
	fi
	codesign --verify --deep --strict "$app"

	zip="$dist/MenuBarExecutor-$version-$arch.zip"
	rm -f "$zip"
	ditto -c -k --sequesterRsrc --keepParent "$app" "$zip"

	# 解压后复验：签名不能被打包破坏，架构不能变。
	unpacked="$work/unpacked-$arch"
	mkdir -p "$unpacked"
	ditto -x -k "$zip" "$unpacked"
	codesign --verify --deep --strict "$unpacked/MenuBarExecutor.app"
	got=$(lipo -archs "$unpacked/MenuBarExecutor.app/Contents/MacOS/MenuBarExecutor")
	if [ "$got" != "$machine_arch" ]; then
		echo "解压后架构不符：期望 ${machine_arch}，实际 $got" >&2
		exit 1
	fi
	printf '    %s  %s  (%s)\n' "$(basename "$zip")" "$(du -h "$zip" | cut -f1)" "$got"
done

echo
echo "产物在 $dist"
echo "发版（确认无误后手动执行）："
for arch in "${archs[@]}"; do
	echo "  gh release upload v$version $dist/MenuBarExecutor-$version-$arch.zip --clobber"
done
