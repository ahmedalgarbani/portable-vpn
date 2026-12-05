#!/usr/bin/env bash
# Builds the VS Code / Antigravity extension as an installable .vsix:
#
#   <out>/portablevpn-vscode-<version>.vsix
#
# It contains the extension (vscode-extension/) and the headless engine
# (cmd/portablevpn-engine) for Windows x64/arm64, Linux x64/arm64 and macOS
# x64/arm64. Install it with "Extensions: Install from VSIX…" in VS Code,
# Antigravity, Cursor, Windsurf, VSCodium…
#
# Needs only Go, zip and sed (no Node.js, no vsce).
#
# Usage: scripts/build-vscode.sh [out-dir] [version]
set -euo pipefail
cd "$(dirname "$0")/.."

OUT="${1:-dist}"
VERSION="${2:-}"
VERSION="${VERSION#v}"
# The marketplace format needs MAJOR.MINOR.PATCH.
if ! [[ "$VERSION" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  VERSION="$(sed -n 's/^  "version": "\([^"]*\)".*/\1/p' vscode-extension/package.json)"
fi
mkdir -p "$OUT"
OUT="$(cd "$OUT" && pwd)"
STAGE="$(mktemp -d)"
trap 'rm -rf "$STAGE"' EXIT
EXT="$STAGE/extension"
mkdir -p "$EXT"

for f in package.json package.nls.json package.nls.ar.json extension.js engine.js README.md CHANGELOG.md; do
  cp "vscode-extension/$f" "$EXT/"
done
cp -r vscode-extension/l10n vscode-extension/media "$EXT/"
sed -i.bak "s/^  \"version\": \"[^\"]*\"/  \"version\": \"$VERSION\"/" "$EXT/package.json" && rm -f "$EXT/package.json.bak"

# Licenses of everything compiled into the engine.
{
  echo "The PortableVPN engine includes the following third-party software."
  echo
  echo "================================================================"
  echo "The Go programming language (standard library)"
  echo "================================================================"
  cat "$(go env GOROOT)/LICENSE"
  GOOS=windows GOARCH=amd64 go list -deps -f '{{with .Module}}{{.Path}} {{.Version}} {{.Dir}}{{end}}' ./cmd/portablevpn-engine |
    sort -u | grep -v '^github.com/ahmedalgarbani/portable-vpn ' |
    while read -r path ver dir; do
      lic="$(ls "$dir" 2>/dev/null | grep -iE '^(LICEN[CS]E|COPYING)(\.md|\.txt)?$' | head -1 || true)"
      echo
      echo "================================================================"
      echo "$path $ver"
      echo "================================================================"
      if [ -n "$lic" ]; then cat "$dir/$lic"; else echo "(license file not found in module)"; fi
    done
} > "$EXT/THIRD_PARTY_NOTICES.txt"

export CGO_ENABLED=0
for target in win32-x64:windows:amd64 win32-arm64:windows:arm64 linux-x64:linux:amd64 linux-arm64:linux:arm64 \
  darwin-x64:darwin:amd64 darwin-arm64:darwin:arm64; do
  IFS=: read -r dir goos goarch <<<"$target"
  exe=portablevpn-engine
  flags="-s -w -X main.version=$VERSION"
  if [ "$goos" = windows ]; then
    exe=portablevpn-engine.exe
    flags="$flags -H windowsgui" # no console window
  fi
  echo "building engine $dir"
  GOOS=$goos GOARCH=$goarch go build -trimpath -ldflags "$flags" -o "$EXT/bin/$dir/$exe" ./cmd/portablevpn-engine
  chmod 755 "$EXT/bin/$dir/$exe"
done

cat > "$STAGE/[Content_Types].xml" <<'EOF'
<?xml version="1.0" encoding="utf-8"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
  <Default Extension=".json" ContentType="application/json"/>
  <Default Extension=".js" ContentType="application/javascript"/>
  <Default Extension=".md" ContentType="text/markdown"/>
  <Default Extension=".txt" ContentType="text/plain"/>
  <Default Extension=".png" ContentType="image/png"/>
  <Default Extension=".exe" ContentType="application/octet-stream"/>
  <Default Extension=".vsixmanifest" ContentType="text/xml"/>
  <Override PartName="/extension/bin/linux-x64/portablevpn-engine" ContentType="application/octet-stream"/>
  <Override PartName="/extension/bin/linux-arm64/portablevpn-engine" ContentType="application/octet-stream"/>
  <Override PartName="/extension/bin/darwin-x64/portablevpn-engine" ContentType="application/octet-stream"/>
  <Override PartName="/extension/bin/darwin-arm64/portablevpn-engine" ContentType="application/octet-stream"/>
</Types>
EOF

cat > "$STAGE/extension.vsixmanifest" <<EOF
<?xml version="1.0" encoding="utf-8"?>
<PackageManifest Version="2.0.0" xmlns="http://schemas.microsoft.com/developer/vsx-schema/2011" xmlns:d="http://schemas.microsoft.com/developer/vsx-schema-design/2011">
  <Metadata>
    <Identity Language="en-US" Id="portablevpn" Version="$VERSION" Publisher="portablevpn"/>
    <DisplayName>PortableVPN — WireGuard VPN for the editor</DisplayName>
    <Description xml:space="preserve">Imports WireGuard .conf files (e.g. from Proton VPN) and sends VS Code, Antigravity and their AI agents, extensions and terminals through the VPN. No installation, no administrator rights.</Description>
    <Tags>vpn,wireguard,proxy,proton,antigravity</Tags>
    <Categories>Other</Categories>
    <GalleryFlags>Public</GalleryFlags>
    <Properties>
      <Property Id="Microsoft.VisualStudio.Code.Engine" Value="^1.82.0"/>
      <Property Id="Microsoft.VisualStudio.Code.ExtensionDependencies" Value=""/>
      <Property Id="Microsoft.VisualStudio.Code.ExtensionPack" Value=""/>
      <Property Id="Microsoft.VisualStudio.Code.ExtensionKind" Value="ui"/>
      <Property Id="Microsoft.VisualStudio.Code.LocalizedLanguages" Value="ar"/>
      <Property Id="Microsoft.VisualStudio.Services.Links.Source" Value="https://github.com/ahmedalgarbani/portable-vpn"/>
    </Properties>
    <Icon>extension/media/icon.png</Icon>
  </Metadata>
  <Installation>
    <InstallationTarget Id="Microsoft.VisualStudio.Code"/>
  </Installation>
  <Dependencies/>
  <Assets>
    <Asset Type="Microsoft.VisualStudio.Code.Manifest" Path="extension/package.json" Addressable="true"/>
    <Asset Type="Microsoft.VisualStudio.Services.Content.Details" Path="extension/README.md" Addressable="true"/>
    <Asset Type="Microsoft.VisualStudio.Services.Content.Changelog" Path="extension/CHANGELOG.md" Addressable="true"/>
    <Asset Type="Microsoft.VisualStudio.Services.Icons.Default" Path="extension/media/icon.png" Addressable="true"/>
  </Assets>
</PackageManifest>
EOF

VSIX="$OUT/portablevpn-vscode-$VERSION.vsix"
rm -f "$VSIX"
(cd "$STAGE" && zip -qr9X "$VSIX" "[Content_Types].xml" extension.vsixmanifest extension)
ls -l "$VSIX"
