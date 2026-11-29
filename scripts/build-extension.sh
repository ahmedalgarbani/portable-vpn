#!/usr/bin/env bash
# Builds the PortableVPN browser extension from extension/:
#
#   <out>/chrome/                       unpacked, for chrome://extensions > Load unpacked
#   <out>/firefox/                      unpacked, for about:debugging > Load Temporary Add-on
#   <out>/PortableVPN-chrome.zip        Chrome / Edge package (also for the Chrome Web Store)
#   <out>/PortableVPN-firefox.xpi       Firefox package (must be signed by Mozilla for normal installs)
#
# Usage: scripts/build-extension.sh [out-dir] [version]
set -euo pipefail
cd "$(dirname "$0")/.."

OUT="${1:-dist/extension}"
VERSION="${2:-}"
VERSION="${VERSION#v}"
FILES="background.js common.js popup.html popup.css popup.js _locales icons"

rm -rf "$OUT"
mkdir -p "$OUT"
for target in chrome firefox; do
  dir="$OUT/$target"
  mkdir -p "$dir"
  for f in $FILES; do
    cp -r "extension/$f" "$dir/"
  done
  cp "extension/manifest.$target.json" "$dir/manifest.json"
  # Browsers only accept 1 to 4 dot-separated numbers as a version.
  if [[ "$VERSION" =~ ^[0-9]+(\.[0-9]+){0,3}$ ]]; then
    sed -i.bak "s/\"version\": \"[^\"]*\"/\"version\": \"$VERSION\"/" "$dir/manifest.json"
    rm -f "$dir/manifest.json.bak"
  fi
done
(cd "$OUT/chrome" && zip -qr9X ../PortableVPN-chrome.zip .)
(cd "$OUT/firefox" && zip -qr9X ../PortableVPN-firefox.xpi .)
echo "extension built in $OUT"
