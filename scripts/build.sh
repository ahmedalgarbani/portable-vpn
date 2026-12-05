#!/usr/bin/env bash
# Builds PortableVPN and packages the Windows builds as portable zip files:
#
#   dist/PortableVPN-<version>-windows-x64.zip     (64-bit Intel/AMD, most PCs)
#   dist/PortableVPN-<version>-windows-x86.zip     (old 32-bit Windows)
#   dist/PortableVPN-<version>-windows-arm64.zip   (Windows on ARM)
#   dist/portablevpn-<version>-linux-amd64         (headless, dashboard only)
#   dist/PortableVPN-<version>-extension-chrome.zip / -firefox.xpi  (browser extension)
#   dist/portablevpn-vscode-<version>.vsix         (VS Code / Antigravity extension)
#
# Usage: scripts/build.sh [version]
set -euo pipefail
cd "$(dirname "$0")/.."

VERSION="${1:-${VERSION:-}}"
if [ -z "$VERSION" ]; then
  VERSION="$(git describe --tags --always --dirty 2>/dev/null || echo dev)"
fi
VERSION="${VERSION#v}"
OUT=dist
rm -rf "$OUT"
mkdir -p "$OUT"
export CGO_ENABLED=0
LDFLAGS="-s -w -X main.version=$VERSION"

# Licenses of everything compiled into the Windows program.
notices() {
  local f="$1"
  {
    echo "PortableVPN includes the following third-party software."
    echo
    echo "================================================================"
    echo "The Go programming language (standard library)"
    echo "================================================================"
    cat "$(go env GOROOT)/LICENSE"
    GOOS=windows GOARCH=amd64 go list -deps -f '{{with .Module}}{{.Path}} {{.Version}} {{.Dir}}{{end}}' . |
      sort -u | grep -v '^github.com/ahmedalgarbani/portable-vpn ' |
      while read -r path ver dir; do
        lic="$(ls "$dir" 2>/dev/null | grep -iE '^(LICEN[CS]E|COPYING)(\.md|\.txt)?$' | head -1 || true)"
        echo
        echo "================================================================"
        echo "$path $ver"
        echo "================================================================"
        if [ -n "$lic" ]; then cat "$dir/$lic"; else echo "(license file not found in module)"; fi
      done
  } > "$f"
}

notices "$OUT/THIRD_PARTY_NOTICES.txt"

# Browser extension (Chrome/Edge folder + zip, Firefox .xpi).
scripts/build-extension.sh "$OUT/extension" "$VERSION"

# Editor extension (.vsix with its own engine). Its version must be X.Y.Z.
VSIX_VERSION="$VERSION"
[[ "$VSIX_VERSION" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || VSIX_VERSION=""
scripts/build-vscode.sh "$OUT" "$VSIX_VERSION"
VSIX="$(ls "$OUT"/portablevpn-vscode-*.vsix)"

for arch in amd64 386 arm64; do
  case "$arch" in
    amd64) label=x64 ;;
    386) label=x86 ;;
    arm64) label=arm64 ;;
  esac
  stage="$OUT/stage-$label/PortableVPN"
  mkdir -p "$stage/configs"
  echo "building windows/$arch"
  GOOS=windows GOARCH=$arch go build -trimpath -ldflags "$LDFLAGS -H windowsgui" -o "$stage/PortableVPN.exe" .
  # Text files with Windows line endings so Notepad shows them correctly.
  sed 's/$/\r/' packaging/README.txt > "$stage/README.txt"
  sed 's/$/\r/' packaging/configs-README.txt > "$stage/configs/README.txt"
  sed 's/$/\r/' "$OUT/THIRD_PARTY_NOTICES.txt" > "$stage/THIRD_PARTY_NOTICES.txt"
  mkdir -p "$stage/extensions"
  cp -r "$OUT/extension/chrome" "$stage/extensions/chrome"
  cp "$OUT/extension/PortableVPN-firefox.xpi" "$stage/extensions/"
  cp "$VSIX" "$stage/extensions/"
  sed 's/$/\r/' packaging/extensions-README.txt > "$stage/extensions/README.txt"
  (cd "$OUT/stage-$label" && zip -qr9 "../PortableVPN-$VERSION-windows-$label.zip" PortableVPN)
  rm -rf "$OUT/stage-$label"
done

cp "$OUT/extension/PortableVPN-chrome.zip" "$OUT/PortableVPN-$VERSION-extension-chrome.zip"
cp "$OUT/extension/PortableVPN-firefox.xpi" "$OUT/PortableVPN-$VERSION-extension-firefox.xpi"
rm -rf "$OUT/extension"

echo "building linux/amd64"
GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "$LDFLAGS" -o "$OUT/portablevpn-$VERSION-linux-amd64" .

(cd "$OUT" && sha256sum PortableVPN-*.zip PortableVPN-*.xpi portablevpn-* > SHA256SUMS.txt)
ls -l "$OUT"
