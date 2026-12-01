#!/bin/bash

# menu-bar-executor Release 打包脚本
# 用法: ./release.sh <version>
# 示例: ./release.sh 1.1.0

set -e

VERSION=${1:-""}
PROJECT_NAME="menu-bar-executor"
SCHEME="MenuBarExecutor"
APP_NAME="MenuBarExecutor"
CONFIG="Release"
PLIST="Resources/Info.plist"
# 构建到 /tmp 而非项目目录：项目位于 iCloud 同步路径下，
# iCloud 会给构建产物注入扩展属性（com.apple.FinderInfo 等），
# 导致 codesign 报 "resource fork, Finder information ... not allowed" 失败。
BUILD_PATH="/tmp/${PROJECT_NAME}-build"

# 检查版本号参数
if [ -z "$VERSION" ]; then
    echo "❌ 请提供版本号"
    echo "用法: ./release.sh <version>"
    echo "示例: ./release.sh 1.1.0"
    exit 1
fi

# 更新 Info.plist 版本号
echo "📝 更新版本号到 ${VERSION}..."
/usr/libexec/PlistBuddy -c "Set :CFBundleShortVersionString ${VERSION}" "$PLIST"

# 更新构建号
SCRIPTS_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/scripts"
if [ -f "$SCRIPTS_DIR/update_build_number.sh" ]; then
    "$SCRIPTS_DIR/update_build_number.sh"
else
    # 如果脚本不存在，使用日期格式
    BUILD_NUMBER=$(date +"%Y%m%d01")
    /usr/libexec/PlistBuddy -c "Set :CFBundleVersion ${BUILD_NUMBER}" "$PLIST"
    echo "Build number updated to ${BUILD_NUMBER}"
fi

# 拉取最新 tag，确保版本信息最新
echo "🔄 拉取最新标签..."
git fetch --tags

# 生成发布说明：与 CI 共用 scripts/release-notes.sh，避免两套规则漂移
generate_release_notes() {
    bash "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/scripts/release-notes.sh"
}

echo "📦 开始构建 ${PROJECT_NAME} v${VERSION} ..."

# 清理并构建（构建到 /tmp，规避 iCloud 扩展属性导致签名失败）
# 工程级的 ENABLE_CODE_COVERAGE=NO 管不到 SPM 包目标，命令行再压一次，与 CI 保持一致
echo "🔨 构建中..."
xcodebuild -project ${PROJECT_NAME}.xcodeproj \
    -scheme ${SCHEME} \
    -configuration ${CONFIG} \
    -derivedDataPath ${BUILD_PATH} \
    ENABLE_CODE_COVERAGE=NO \
    clean build

# 获取构建产物路径（与上面的 derivedDataPath 对应）
BUILD_DIR="${BUILD_PATH}/Build/Products/${CONFIG}"
APP_PATH="${BUILD_DIR}/${APP_NAME}.app"

if [ ! -d "${APP_PATH}" ]; then
    echo "❌ 构建失败：找不到 ${APP_PATH}"
    exit 1
fi

# 创建 Release 目录
RELEASE_DIR="Release"
rm -rf ${RELEASE_DIR}
mkdir -p ${RELEASE_DIR}

# 复制 app
echo "📂 复制应用..."
cp -R "${APP_PATH}" "./${RELEASE_DIR}/"

# 打包成 zip
echo "🗜️ 打包中..."
cd ${RELEASE_DIR}
zip -r ${APP_NAME}-${VERSION}.zip ${APP_NAME}.app
cd ..

# 生成并保存发布说明
RELEASE_NOTES=$(generate_release_notes)
echo "${RELEASE_NOTES}" | tee "./${RELEASE_DIR}/RELEASE_NOTES.md"

echo ""
echo "✅ 完成！"
echo "📁 输出文件:"
echo "   - Release/${APP_NAME}-${VERSION}.zip"
echo "   - Release/RELEASE_NOTES.md"
echo ""
echo "下一步（正式发版由 GitHub Actions 自动构建并上传，本脚本只做本地自测）："
echo "   git add Resources/Info.plist && git commit -m \"chore: bump version to ${VERSION}\" && git tag -a v${VERSION} -m \"version ${VERSION}\" && git push origin main v${VERSION}"
echo ""
echo "本地生成的发布说明预览:"
echo "────────────────────────────────────────"
echo "${RELEASE_NOTES}"
echo "────────────────────────────────────────"
