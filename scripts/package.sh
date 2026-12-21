#!/usr/bin/env bash
# 构建按架构分开的发布包，并逐个复验签名与架构。
#
#   ./scripts/package.sh              # 出 arm64 与 amd64 两个包
#   ./scripts/package.sh arm64        # 只出其中一个
#   MBE_DIST_DIR=/tmp/dist ./scripts/package.sh
#
# 产物：<dist>/<slug>-<version>-<arch>.dmg 给人下载；
# <slug>-<version>-darwin-<arch>.tar.gz 与 update-darwin-<arch>.json 给自更新用，
# 由 mygo 签名生成，没私钥就不出，所以先取密钥再构建；
# 公钥在 app/mygo.json 的 updates.publicKey，与私钥 MYGO_UPDATER_PRIVATE_KEY 成对更换。
# 发版走 CI：推 v* tag 由 .github/workflows/release.yml 跑本脚本并挂资产。
# 本机跑只写 dist/，不上传；需要手动上传时用输出末尾打印的 gh 命令。
set -euo pipefail

source "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/lib/help.sh"
case "${1:-}" in
  -h | --help)
    print_help "$0"
    exit 0
    ;;
esac

root=$(cd "$(dirname "$0")/.." && pwd)
app_dir="$root/app"
version=$(sed -n 's/.*"version": *"\([^"]*\)".*/\1/p' "$app_dir/mygo.json" | head -1)
if [ -z "$version" ]; then
	echo "读不到 app/mygo.json 的 version" >&2
	exit 1
fi
# 归档名用的是 mygo.json 的 slug，别在这里另写一份。
slug=$(sed -n 's/.*"slug": *"\([^"]*\)".*/\1/p' "$app_dir/mygo.json" | head -1)
if [ -z "$slug" ]; then
	echo "读不到 app/mygo.json 的 slug" >&2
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
	echo "找不到 mygo。先运行：go install github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.14" >&2
	exit 1
fi

# 私钥读 MYGO_UPDATER_PRIVATE_KEY，没设就取 mygo keygen 的默认文件。
key_file=${MBE_UPDATE_PRIVATE_KEY_FILE:-$HOME/Library/Application Support/mygo/update-keys/mygo-update.key}
if [ -z "${MYGO_UPDATER_PRIVATE_KEY:-}" ]; then
	if [ -f "$key_file" ]; then
		MYGO_UPDATER_PRIVATE_KEY=$(cat "$key_file")
	else
		echo "没有更新签名私钥：设置 MYGO_UPDATER_PRIVATE_KEY，或用 mygo keygen 生成 $key_file" >&2
		exit 1
	fi
fi
export MYGO_UPDATER_PRIVATE_KEY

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
	out="$work/$arch/darwin-$arch"
	(cd "$app_dir" && "$mygo" build -platform "darwin/$arch" -o "$work/$arch" >/dev/null)
	app="$out/MenuBarExecutor.app"
	if [ ! -d "$app" ]; then
		echo "构建失败：找不到 $app" >&2
		exit 1
	fi

	got=$(lipo -archs "$app/Contents/MacOS/MenuBarExecutor")
	if [ "$got" != "$machine_arch" ]; then
		echo "架构不符：期望 ${machine_arch}，产物是 $got" >&2
		exit 1
	fi
	# 下发的是 dmg：挂载后复验，签名不能被打包破坏，架构不能变。
	dmg="$out/$slug-$version-$arch.dmg"
	if [ ! -s "$dmg" ]; then
		echo "构建失败：找不到 $dmg" >&2
		exit 1
	fi
	mnt="$work/mnt-$arch"
	mkdir -p "$mnt"
	# 用 hdiutil 不用 diskutil image attach：后者新系统才有，CI 与 macOS 14 上未必在。
	if ! hdiutil attach -readonly -nobrowse -noautoopen -mountpoint "$mnt" "$dmg" >/dev/null; then
		echo "挂载不了 $dmg" >&2
		exit 1
	fi
	# 后面每一处失败都要先卸载，别把卷留在 /Volumes。
	detach() { hdiutil detach "$mnt" >/dev/null 2>&1 || true; }
	if ! codesign --verify --deep --strict "$mnt/MenuBarExecutor.app"; then
		detach
		echo "dmg 里的签名验不过：$dmg" >&2
		exit 1
	fi
	got=$(lipo -archs "$mnt/MenuBarExecutor.app/Contents/MacOS/MenuBarExecutor")
	detach
	if [ "$got" != "$machine_arch" ]; then
		echo "dmg 里架构不符：期望 ${machine_arch}，实际 $got" >&2
		exit 1
	fi
	name=$(basename "$dmg")
	cp -f "$dmg" "$dist/$name"
	printf '    %s  %s  (%s)\n' "$name" "$(du -h "$dist/$name" | cut -f1)" "$got"

	# 自更新的归档与清单由 mygo 写在同一目录，一起收进 dist 并确认存在：
	# 少了任何一份，发布出去的客户端就收不到更新。
	for name in "$slug-$version-darwin-$arch.tar.gz" "update-darwin-$arch.json"; do
		if [ ! -s "$out/$name" ]; then
			echo "缺少自更新文件：$out/${name}（私钥不对或 CHANGELOG.md 缺 $version 段）" >&2
			exit 1
		fi
		cp -f "$out/$name" "$dist/$name"
		printf '    %s  %s\n' "$name" "$(du -h "$dist/$name" | cut -f1)"
	done
done

echo
echo "产物在 $dist"
echo "发版（确认无误后手动执行）："
for arch in "${archs[@]}"; do
	echo "  gh release upload v$version $dist/$slug-$version-$arch.dmg \\"
	echo "    $dist/$slug-$version-darwin-$arch.tar.gz $dist/update-darwin-$arch.json --clobber"
done
