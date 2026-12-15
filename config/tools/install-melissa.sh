#!/bin/bash
#MISE description="macOSに公式インストーラからMelissaを導入"
set -euo pipefail

if [[ $(uname -s) != Darwin ]]; then
    printf '%s\n' 'このインストーラはmacOS用です。' >&2
    exit 1
fi

package_id=com.melissa-audio.melissa
if [[ -d /Applications/Melissa.app && -d /Library/Melissa ]] &&
    /usr/sbin/pkgutil --pkg-info "$package_id" >/dev/null 2>&1; then
    printf '%s\n' 'Melissaは導入済みです。'
    exit 0
fi

url=https://github.com/mosynthkey/Melissa/releases/download/v4.5.0/Melissa_4_5_0.dmg
sha256=3b2dfaf96b2e0f7f6e11f80d3d1c204b08b99470b5f2dd7b380480724072988f
temp_dir=$(mktemp -d "${TMPDIR:-/tmp}/mise-melissa.XXXXXXXX")
image="$temp_dir/Melissa.dmg"
mountpoint="$temp_dir/volume"
mounted=false

cleanup() {
    if "$mounted" && ! /usr/bin/hdiutil detach "$mountpoint" >/dev/null; then
        printf 'DMGの取り外しに失敗しました。作業ディレクトリは %s です。\n' "$temp_dir" >&2
        return
    fi
    rm -rf -- "$temp_dir"
}
trap cleanup EXIT

/usr/bin/curl --fail --silent --show-error --location --retry 2 --output "$image" "$url"
printf '%s  %s\n' "$sha256" "$image" | /usr/bin/shasum -a 256 -c -
mkdir "$mountpoint"
/usr/bin/hdiutil attach -readonly -nobrowse -mountpoint "$mountpoint" "$image" >/dev/null
mounted=true

shopt -s nullglob
packages=("$mountpoint"/*.pkg)
if (( ${#packages[@]} != 1 )); then
    printf '%s\n' 'MelissaのDMGに含まれるパッケージを特定できませんでした。' >&2
    exit 1
fi

/usr/bin/sudo /usr/sbin/installer -pkg "${packages[0]}" -target /
/usr/sbin/pkgutil --pkg-info "$package_id" >/dev/null
[[ -d /Applications/Melissa.app && -d /Library/Melissa ]]
