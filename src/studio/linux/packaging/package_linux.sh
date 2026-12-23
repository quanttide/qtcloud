#!/usr/bin/env bash
# 构建 Studio Linux .deb 与 SHA256SUMS。
#
# 用法：
#   package_linux.sh [--tag studio/vX.Y.Z[-stage.N]] [--output-dir DIR]
#   package_linux.sh --map-version <SemVer>
#
# 前置：已执行 `flutter build linux --release`，产物位于
# src/studio/build/linux/x64/release/bundle。

set -euo pipefail
umask 022

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
STUDIO_DIR="$(cd "$SCRIPT_DIR/../.." && pwd)"
REPO_ROOT="$(cd "$STUDIO_DIR/../.." && pwd)"
BUNDLE_DIR="$STUDIO_DIR/build/linux/x64/release/bundle"
OUTPUT_DIR="$STUDIO_DIR/build/linux/packaging"

# SemVer → Debian 版本：
#   0.1.1-alpha.1 → 0.1.1~alpha1
#   0.1.1-beta.1  → 0.1.1~beta1
#   0.1.1-rc.1    → 0.1.1~rc1
#   0.1.1         → 0.1.1
# `~` 让预发布版本排序低于正式版；同阶段序号递增由 dpkg 正确比较。
semver_to_deb_version() {
  local version="${1:-}"
  local pattern='^([0-9]+\.[0-9]+\.[0-9]+)(-(alpha|beta|rc)\.([0-9]+))?$'
  if [[ ! "$version" =~ $pattern ]]; then
    echo "不支持的版本号格式: $version（期望 X.Y.Z 或 X.Y.Z-(alpha|beta|rc).N）" >&2
    return 1
  fi
  local core="${BASH_REMATCH[1]}"
  local stage="${BASH_REMATCH[3]:-}"
  local number="${BASH_REMATCH[4]:-}"
  if [[ -n "$stage" ]]; then
    printf '%s~%s%s\n' "$core" "$stage" "$number"
  else
    printf '%s\n' "$core"
  fi
}

# 制品文件名用版本：GitHub Release 资产名不允许 `~`（会被替换成 `.`），
# 这里主动用 GitHub 安全的形式，保证 SHA256SUMS 与实际资产名一致。
#   0.1.1~alpha1 → 0.1.1.alpha1
semver_to_asset_version() {
  local deb_version
  deb_version="$(semver_to_deb_version "${1:-}")" || return 1
  printf '%s\n' "$deb_version" | tr '~' '.'
}

TAG=""
while [[ $# -gt 0 ]]; do
  case "$1" in
    --map-version)
      semver_to_deb_version "${2:-}"
      exit 0
      ;;
    --map-asset-version)
      semver_to_asset_version "${2:-}"
      exit 0
      ;;
    --tag)
      TAG="${2:-}"
      shift 2
      ;;
    --output-dir)
      OUTPUT_DIR="${2:-}"
      shift 2
      ;;
    *)
      echo "未知参数: $1" >&2
      exit 2
      ;;
  esac
done

PUBSPEC_VERSION="$(awk '/^version:[[:space:]]*/ {print $2; exit}' "$STUDIO_DIR/pubspec.yaml")"
if [[ -z "$PUBSPEC_VERSION" ]]; then
  echo "无法从 $STUDIO_DIR/pubspec.yaml 读取 version" >&2
  exit 1
fi

if [[ -n "$TAG" ]]; then
  expected_tag="studio/v${PUBSPEC_VERSION}"
  if [[ "$TAG" != "$expected_tag" ]]; then
    echo "tag 与 pubspec 版本不一致: tag=$TAG, pubspec=$PUBSPEC_VERSION（期望 $expected_tag）" >&2
    exit 1
  fi
fi

DEB_VERSION="$(semver_to_deb_version "$PUBSPEC_VERSION")"
ASSET_VERSION="$(semver_to_asset_version "$PUBSPEC_VERSION")"
BINARY="$BUNDLE_DIR/qtcloud_studio"
if [[ ! -x "$BINARY" ]]; then
  echo "未找到 Linux 构建产物: $BINARY（请先执行 flutter build linux --release）" >&2
  exit 1
fi

ICON_DIR="$STUDIO_DIR/web/icons"
for icon in "$ICON_DIR/Icon-192.png" "$ICON_DIR/Icon-512.png"; do
  if [[ ! -f "$icon" ]]; then
    echo "缺少图标文件: $icon" >&2
    exit 1
  fi
done
if ! command -v convert >/dev/null 2>&1; then
  echo "缺少 ImageMagick convert（用于生成多尺寸图标），请安装 imagemagick" >&2
  exit 1
fi
ICON_SIZES="32 48 64 128 256"

STAGE="$(mktemp -d "${TMPDIR:-/tmp}/qtcloud-studio-deb.XXXXXX")"
chmod 0755 "$STAGE"
trap 'rm -rf "$STAGE"' EXIT

mkdir -p \
  "$STAGE/opt/qtcloud-studio" \
  "$STAGE/usr/bin" \
  "$STAGE/usr/share/applications" \
  "$STAGE/usr/share/icons/hicolor/192x192/apps" \
  "$STAGE/usr/share/icons/hicolor/512x512/apps" \
  "$STAGE/usr/share/doc/qtcloud-studio" \
  "$STAGE/DEBIAN"

cp -a "$BUNDLE_DIR/." "$STAGE/opt/qtcloud-studio/"
chmod 755 "$STAGE/opt/qtcloud-studio/qtcloud_studio"

# wrapper 解析到 /opt 下的真实二进制，保持 $ORIGIN/lib 指向 bundle 内 lib/
cat > "$STAGE/usr/bin/qtcloud-studio" <<'EOF'
#!/bin/sh
exec /opt/qtcloud-studio/qtcloud_studio "$@"
EOF
chmod 755 "$STAGE/usr/bin/qtcloud-studio"

install -m 0644 "$SCRIPT_DIR/qtcloud-studio.desktop" \
  "$STAGE/usr/share/applications/qtcloud-studio.desktop"
install -m 0644 "$ICON_DIR/Icon-192.png" \
  "$STAGE/usr/share/icons/hicolor/192x192/apps/qtcloud-studio.png"
install -m 0644 "$ICON_DIR/Icon-512.png" \
  "$STAGE/usr/share/icons/hicolor/512x512/apps/qtcloud-studio.png"
for size in $ICON_SIZES; do
  icon_dir="$STAGE/usr/share/icons/hicolor/${size}x${size}/apps"
  install -d -m 0755 "$icon_dir"
  convert "$ICON_DIR/Icon-512.png" -resize "${size}x${size}" \
    "$icon_dir/qtcloud-studio.png"
  chmod 0644 "$icon_dir/qtcloud-studio.png"
done

# 许可信息写入 Debian copyright 文件，不写入 control 的 License 字段
{
  printf 'Format: https://www.debian.org/doc/packaging-manuals/copyright-format/1.0/\n'
  printf 'Upstream-Name: qtcloud-studio\n'
  printf 'Source: https://github.com/quanttide/qtcloud\n\n'
  printf 'Files: *\n'
  printf 'Copyright: QuantTide\n'
  printf 'License: Apache-2.0\n'
  sed -e 's/^$/./' -e 's/^/ /' "$REPO_ROOT/LICENSE"
} > "$STAGE/usr/share/doc/qtcloud-studio/copyright"
chmod 0644 "$STAGE/usr/share/doc/qtcloud-studio/copyright"

# 归一化目录权限（mktemp/cp 可能带入 0700 或 0775）
chmod 0755 "$STAGE"
find "$STAGE" -type d -exec chmod 0755 {} +

INSTALLED_SIZE="$(du -sk "$STAGE/opt" "$STAGE/usr" | awk '{sum += $1} END {print sum}')"
cat > "$STAGE/DEBIAN/control" <<EOF
Package: qtcloud-studio
Version: $DEB_VERSION
Architecture: amd64
Maintainer: QuantTide <opensource@quanttide.com>
Section: office
Priority: optional
Homepage: https://github.com/quanttide/qtcloud
Installed-Size: $INSTALLED_SIZE
Depends: libatk1.0-0 (>= 2.7.91) | libatk1.0-0t64 (>= 2.7.91), libc6 (>= 2.34), libcairo-gobject2 (>= 1.10.0), libcairo2 (>= 1.14.0), libepoxy0 (>= 1.0), libfontconfig1 (>= 2.12.6), libgcc-s1 (>= 3.0), libgdk-pixbuf-2.0-0 (>= 2.22.0), libglib2.0-0 (>= 2.40.0) | libglib2.0-0t64 (>= 2.40.0), libgtk-3-0 (>= 3.21.4) | libgtk-3-0t64 (>= 3.21.4), libharfbuzz0b (>= 0.6.0), libpango-1.0-0 (>= 1.29.4), libpangocairo-1.0-0 (>= 1.14.0), libstdc++6 (>= 4.1.1), zlib1g (>= 1:1.1.4)
Recommends: fonts-noto-cjk
Description: 量潮云 Studio desktop workspace
 QtCloud Studio Linux desktop client for managing organizations, projects,
 categories and resources through the QtCloud API.
EOF
chmod 0644 "$STAGE/DEBIAN/control"

mkdir -p "$OUTPUT_DIR"
DEB_NAME="qtcloud-studio_${ASSET_VERSION}_amd64.deb"
DEB_PATH="$OUTPUT_DIR/$DEB_NAME"
rm -f "$DEB_PATH" "$OUTPUT_DIR/SHA256SUMS"
dpkg-deb --root-owner-group --build "$STAGE" "$DEB_PATH"
chmod 0644 "$DEB_PATH"
(cd "$OUTPUT_DIR" && sha256sum "$DEB_NAME" > SHA256SUMS)

echo "Package: $DEB_PATH"
echo "Checksum: $OUTPUT_DIR/SHA256SUMS"
