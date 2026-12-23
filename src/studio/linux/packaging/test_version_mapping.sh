#!/usr/bin/env bash
# 校验 SemVer → Debian 版本映射与 dpkg 排序语义。

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PACKAGE_SCRIPT="$SCRIPT_DIR/package_linux.sh"

map_version() {
  bash "$PACKAGE_SCRIPT" --map-version "$1"
}

map_asset_version() {
  bash "$PACKAGE_SCRIPT" --map-asset-version "$1"
}

assert_eq() {
  local actual="$1"
  local expected="$2"
  if [[ "$actual" != "$expected" ]]; then
    echo "映射失败: actual='$actual' expected='$expected'" >&2
    exit 1
  fi
}

less() {
  local left="$1"
  local right="$2"
  dpkg --compare-versions "$left" lt "$right"
}

assert_eq "$(map_version 0.1.1-alpha.1)" "0.1.1~alpha1"
assert_eq "$(map_version 0.1.1-alpha.2)" "0.1.1~alpha2"
assert_eq "$(map_version 0.1.1-beta.1)" "0.1.1~beta1"
assert_eq "$(map_version 0.1.1-beta.2)" "0.1.1~beta2"
assert_eq "$(map_version 0.1.1-rc.1)" "0.1.1~rc1"
assert_eq "$(map_version 0.1.1-rc.2)" "0.1.1~rc2"
assert_eq "$(map_version 0.1.1)" "0.1.1"

# 制品文件名用版本：GitHub Release 资产名不允许 `~`，替换为 `.`。
assert_eq "$(map_asset_version 0.1.1-alpha.1)" "0.1.1.alpha1"
assert_eq "$(map_asset_version 0.1.1-alpha.2)" "0.1.1.alpha2"
assert_eq "$(map_asset_version 0.1.1-beta.1)" "0.1.1.beta1"
assert_eq "$(map_asset_version 0.1.1-rc.1)" "0.1.1.rc1"
assert_eq "$(map_asset_version 0.1.1)" "0.1.1"
if map_asset_version "0.1.1-alpha.1" | grep -q '~'; then
  echo "制品文件名不应包含 ~: 0.1.1-alpha.1" >&2
  exit 1
fi

if map_version "0.1.1-gamma.1" >/dev/null 2>&1; then
  echo "不支持的后缀应被拒绝: 0.1.1-gamma.1" >&2
  exit 1
fi

# Debian `~`：预发布低于同版本正式版；同阶段序号递增；跨阶段有序。
less "0.1.1~alpha1" "0.1.1~alpha2"
less "0.1.1~alpha2" "0.1.1~beta1"
less "0.1.1~beta1" "0.1.1~beta2"
less "0.1.1~beta2" "0.1.1~rc1"
less "0.1.1~rc1" "0.1.1~rc2"
less "0.1.1~rc2" "0.1.1"
less "0.1.0" "0.1.1~alpha1"

echo "version mapping tests passed"
