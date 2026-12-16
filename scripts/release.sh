#!/usr/bin/env bash
# 一条命令发版：改版本号、补更新说明、跑校验、重出演示动图、提交、打 tag、推送。
#
#   ./scripts/release.sh                 # 自动定版本：有 breaking 加 X，有 feat 加 Y，否则加 Z
#   ./scripts/release.sh 1.11.0          # 指定版本（可带 v 前缀）
#   ./scripts/release.sh --minor         # 手动覆盖成 Y+1，--patch、--major 同理
#   ./scripts/release.sh --dry-run       # 只打印计划，不动文件、不提交、不推送
#   ./scripts/release.sh --no-push       # 提交并打 tag，但不推
#   ./scripts/release.sh --skip-demo     # 不重出演示动图（没装 ffmpeg 时用）
#   ./scripts/release.sh --yes           # 不交互确认
#
# 顺序是「先全部做完再推送」：中途任何一步失败都不会留下推出去的半成品。
# 推送 tag 后 .github/workflows/release.yml 自动出 arm64 与 amd64 两个包，建成
# Release 直接对外可见，客户端下一次检查更新就能看到。
set -euo pipefail

source "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/lib/help.sh"
# 本脚本会 cd 到仓库根再解析参数，所以先记住自己的绝对路径，否则 --help 打不开自己。
self="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/$(basename "${BASH_SOURCE[0]}")"

root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"

dry_run=0
push=1
demo=1
assume_yes=0
kind=""
version=""

while [ $# -gt 0 ]; do
	case "$1" in
	--dry-run) dry_run=1 ;;
	--no-push) push=0 ;;
	--skip-demo) demo=0 ;;
	--yes | -y) assume_yes=1 ;;
	--patch | --minor | --major) kind="${1#--}" ;;
	-h | --help)
		print_help "$self"
		exit 0
		;;
	-*)
		echo "不认识的参数：$1" >&2
		exit 1
		;;
	*)
		version="${1#v}"
		;;
	esac
	shift
done

die() {
	echo "$1" >&2
	exit 1
}

step() {
	printf '\n==> %s\n' "$1"
}

# 版本号只有 app/mygo.json 一处，tag 由 check-version.sh 对齐。
json_version() {
	sed -n 's/.*"version": *"\([^"]*\)".*/\1/p' app/mygo.json | head -1
}

# 补 CHANGELOG.md 里当前版本的段，按上个 tag 以来的提交写：这段就是用户
# 在更新窗口里看到的内容，只收面向用户的类型（feat、fix、perf、refactor 等）。
# chore、docs、test、ci、build、style 是内部改动，写进去用户看不懂。
changelog_section() {
	local file=CHANGELOG.md line tmp entries base range
	if grep -Eq "^## ${version//./\\.}([ (（]|$)" "$file"; then
		echo "    已有 $version 段，保留手写内容"
		return
	fi
	[ "$(sed -n 1p "$file")" = "# 更新日志" ] || die "$file 第一行必须是「# 更新日志」。"
	base=$(git describe --tags --abbrev=0 HEAD 2>/dev/null || true)
	if [ -n "$base" ]; then range="$base..HEAD"; else range="HEAD"; fi
	entries=$(git log --no-merges --reverse --pretty=format:'- %s' "$range" |
		grep -Ev '^- (chore|docs|test|ci|build|style)(\([^)]*\))?!?:' || true)
	[ -n "$entries" ] || die "自 ${base:-首个提交} 起没有面向用户的提交。先手写 CHANGELOG.md 的 $version 段再发版。"
	line=$(grep -n '^## ' "$file" | head -1 | cut -d: -f1)
	[ -n "$line" ] || line=$(($(wc -l <"$file") + 1))
	tmp=$(mktemp)
	{
		head -n $((line - 1)) "$file"
		printf '## %s (%s)\n\n' "$version" "$(date +%F)"
		printf '%s\n\n' "$entries"
		tail -n +"$line" "$file"
	} >"$tmp"
	mv "$tmp" "$file"
	echo "    新写 $version 段（自 ${base:-首个提交}）："
	printf '%s\n' "$entries" | sed 's/^/      /'
}

# 逐段比较 a < b：成立返回 0。
version_lt() {
	local pa pb i
	IFS=. read -r -a pa <<<"$1"
	IFS=. read -r -a pb <<<"$2"
	for i in 0 1 2; do
		if [ "${pa[i]:-0}" -lt "${pb[i]:-0}" ]; then return 0; fi
		if [ "${pa[i]:-0}" -gt "${pb[i]:-0}" ]; then return 1; fi
	done
	return 1
}

bump() {
	local parts
	IFS=. read -r -a parts <<<"$1"
	case "$2" in
	patch) echo "${parts[0]}.${parts[1]}.$((parts[2] + 1))" ;;
	minor) echo "${parts[0]}.$((parts[1] + 1)).0" ;;
	major) echo "$((parts[0] + 1)).0.0" ;;
	esac
}

# ---- 预检：不做任何修改 ----

step "预检"

branch=$(git rev-parse --abbrev-ref HEAD)
[ "$branch" = "main" ] || die "当前分支是 ${branch}，发版只在 main 上做。"

dirty=$(git status --porcelain --untracked-files=no)
[ -z "$dirty" ] || die "有未提交的改动，先提交或 stash：
$dirty"

git remote get-url origin >/dev/null 2>&1 || die "没有 origin 远程。"

echo "    拉取 origin/main"
git fetch --quiet origin main
behind=$(git rev-list --count HEAD..origin/main)
[ "$behind" = 0 ] || die "本地 main 落后 origin/main $behind 个提交，先 git pull：这时发版会漏掉远程的改动。"

# 领先不拦：push tag 时提交会一起推上去，脚本后面本来也先推 main。列出来是为了
# 别把没打算发的提交顺手捎上去。
ahead=$(git rev-list --count origin/main..HEAD)
if [ "$ahead" -gt 0 ]; then
	echo "    $ahead 个提交还没推送，会跟着一起发出去："
	git log --oneline --no-decorate origin/main..HEAD | sed 's/^/      /' | head -20
	if [ "$ahead" -gt 20 ]; then echo "      ...（共 $ahead 个）"; fi
	if [ "$assume_yes" = 0 ] && [ "$dry_run" = 0 ]; then
		printf '    继续？[y/N] '
		read -r answer || die "需要交互输入确认，或加 --yes 跳过。"
		case "$answer" in
		y | Y | yes) ;;
		*) die "已取消，没有改动任何文件。" ;;
		esac
	fi
fi

cur_json=$(json_version)
[ -n "$cur_json" ] || die "读不到 app/mygo.json 的 version。"
echo "    当前版本 $cur_json"

if [ -z "$version" ]; then
	if [ -n "$kind" ]; then
		version=$(bump "$cur_json" "$kind")
		echo "    手动指定按 $kind 递增"
	else
		# 版本由提交定：破坏性变更加 X，feat 加 Y，其余加 Z。
		base=$(git describe --tags --abbrev=0 HEAD 2>/dev/null || true)
		if [ -n "$base" ]; then
			from="$base"
			label="$base"
		else
			from=$(git rev-list --max-parents=0 HEAD | tail -1)
			label="首个提交"
		fi
		total=$(git rev-list --count "$from..HEAD")
		# 标题写成 type!: 或 type(scope)!:，以及正文里的 BREAKING CHANGE: 都算破坏性变更。
		# 分开扫：正文里普通的 xxx!: 文本不算。
		breaking_subject=$(git log --no-merges --format=%s "$from..HEAD" |
			grep -cE '^[A-Za-z]+(\([^)]*\))?!:' || true)
		breaking_body=$(git log --no-merges --format=%b "$from..HEAD" |
			grep -cE '^BREAKING[ -]CHANGE:' || true)
		breaking=$((breaking_subject + breaking_body))
		feats=$(git log --no-merges --format=%s "$from..HEAD" | grep -cE '^feat(\(|!|:)' || true)
		if [ "$breaking" -gt 0 ]; then
			kind="major"
			echo "    自 $label 起 $total 个提交，其中 $breaking 处破坏性变更 → 主版本 +1"
		elif [ "$feats" -gt 0 ]; then
			kind="minor"
			echo "    自 $label 起 $total 个提交，其中 $feats 个 feat → 次版本 +1"
		else
			kind="patch"
			echo "    自 $label 起 $total 个提交，没有 feat → 修订号 +1"
		fi
		version=$(bump "$cur_json" "$kind")
	fi
	if [ "$assume_yes" = 0 ] && [ "$dry_run" = 0 ]; then
		printf '    新版本号 [%s]: ' "$version"
		read -r answer || answer=""
		if [ -n "$answer" ]; then
			version="${answer#v}"
		fi
	fi
fi

[[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || die "版本号格式不对：${version}（要 X.Y.Z）"
version_lt "$cur_json" "$version" || die "新版本 ${version} 没有高于当前 ${cur_json}。"

if git rev-parse -q --verify "refs/tags/v$version" >/dev/null; then
	die "本地已有 tag v${version}。"
fi
if [ "$dry_run" = 0 ] && git ls-remote --exit-code --tags origin "refs/tags/v$version" >/dev/null 2>&1; then
	die "远程已有 tag v${version}。"
fi

if [ "$demo" = 1 ]; then
	for bin in ffmpeg ffprobe; do
		command -v "$bin" >/dev/null 2>&1 || die "没有 ${bin}（brew install ffmpeg），或者加 --skip-demo。"
	done
fi

echo "    发版：$cur_json → $version"
if [ "$dry_run" = 1 ]; then
	step "dry-run：只打印计划，不动文件"
	echo "    改 app/mygo.json 的版本号为 $version"
	echo "    按上个 tag 以来面向用户的提交补 CHANGELOG.md 的 $version 段（没有就自己写）"
	echo "    ./scripts/check.sh"
	if [ "$demo" = 1 ]; then echo "    ./scripts/render-demo.sh --gif"; fi
	echo "    git add app/mygo.json CHANGELOG.md [assets/demo.gif]"
	echo "    git commit -m 'chore: 发布 v$version'"
	echo "    git tag -a v$version -m v$version"
	echo "    ./scripts/check-version.sh --require-tag"
	if [ "$push" = 1 ]; then
		echo "    git push origin main && git push origin v$version"
	else
		echo "    （--no-push：不推送）"
	fi
	exit 0
fi

# ---- 改版本号与更新说明 ----

step "改版本号为 $version"
sed -i '' -E "s/(\"version\": *\")[^\"]*(\")/\1$version\2/" app/mygo.json

got_json=$(json_version)
[ "$got_json" = "$version" ] || die "app/mygo.json 没改成 ${version}（读到 ${got_json}）。"
echo "    mygo.json 是 $version"

step "补 CHANGELOG.md 的 $version 段"
changelog_section

# ---- 校验与演示 ----

step "跑校验（scripts/check.sh）"
./scripts/check.sh

if [ "$demo" = 1 ]; then
	step "重出演示动图"
	log=$(mktemp)
	if ! ./scripts/render-demo.sh --gif >"$log" 2>&1; then
		echo "渲染失败，日志：" >&2
		cat "$log" >&2
		rm -f "$log"
		die "演示动图渲染失败。"
	fi
	rm -f "$log"
	if git diff --quiet -- assets/demo.gif; then
		echo "    动图无变化"
		demo_changed=0
	else
		echo "    动图有更新"
		demo_changed=1
	fi
else
	echo
	echo "==> 跳过演示动图（--skip-demo）"
	demo_changed=0
fi

# ---- 提交与 tag ----

step "提交"
git add app/mygo.json CHANGELOG.md
if [ "$demo_changed" = 1 ]; then
	git add assets/demo.gif
fi
echo "    暂存："
git diff --cached --name-only | sed 's/^/      /'

if [ "$demo_changed" = 1 ]; then
	demo_note="演示动图已重出"
else
	demo_note="演示动图无变化"
fi
if [ "$assume_yes" = 0 ]; then
	printf '    确认提交并打 tag v%s？[y/N] ' "$version"
	read -r answer || die "需要交互输入确认，或加 --yes 跳过。"
	case "$answer" in
	y | Y | yes) ;;
	*)
		git checkout -- app/mygo.json CHANGELOG.md assets/demo.gif 2>/dev/null || true
		die "已取消，改动已还原。"
		;;
	esac
fi

git commit --quiet -F - <<EOF
chore: 发布 v$version

- app/mygo.json 的版本号改为 $version
- CHANGELOG.md 补上 $version 段
- $demo_note
EOF
echo "    $(git log --oneline -1)"

step "打 tag v$version"
git tag -a "v$version" -m "v$version"
./scripts/check-version.sh --require-tag

# ---- 推送 ----

if [ "$push" = 0 ]; then
	step "完成（--no-push，未推送）"
	echo "    提交与 tag 都在本地。要发版再执行："
	echo "    git push origin main && git push origin v$version"
	exit 0
fi

step "推送"
git push origin main
git push origin "v$version"

step "完成"
echo "    版本 v$version 已推送，Release workflow 正在出双架构包："
echo "    https://github.com/11ze/menu-bar-executor/actions/workflows/release.yml"
echo "    出完即对外发布，客户端检查更新就能看到："
echo "    https://github.com/11ze/menu-bar-executor/releases"
