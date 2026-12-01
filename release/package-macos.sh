#!/usr/bin/env bash
set -euo pipefail

# 在 macOS 上为两种 CPU 编译，再合并为无需 Rosetta 的通用 .app。
version="${RELEASE_VERSION:-0.0.0}"
version="${version#v}"
if [[ ! "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  echo "Expected a numeric x.y.z release version" >&2
  exit 1
fi
export CGO_ENABLED=1
export MACOSX_DEPLOYMENT_TARGET="${MACOSX_DEPLOYMENT_TARGET:-13.0}"
app="dist/macos/gytdlp.app"
mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources" dist/icon.iconset
for arch in amd64 arm64; do
  clang_arch="$arch"
  if [[ "$arch" == amd64 ]]; then clang_arch=x86_64; fi
  GOOS=darwin GOARCH="$arch" CC=clang \
    CGO_CFLAGS="-arch $clang_arch" CGO_LDFLAGS="-arch $clang_arch" \
    go build -trimpath -ldflags '-s -w' -o "dist/gytdlp-$arch" .
done
lipo -create dist/gytdlp-amd64 dist/gytdlp-arm64 -output "$app/Contents/MacOS/gytdlp"
lipo "$app/Contents/MacOS/gytdlp" -verify_arch x86_64 arm64
chmod +x "$app/Contents/MacOS/gytdlp"

for size in 16 32 128 256 512; do
  sips -z "$size" "$size" assets/icon.png --out "dist/icon.iconset/icon_${size}x${size}.png" >/dev/null
  double=$((size * 2))
  sips -z "$double" "$double" assets/icon.png --out "dist/icon.iconset/icon_${size}x${size}@2x.png" >/dev/null
done
iconutil -c icns dist/icon.iconset -o "$app/Contents/Resources/icon.icns"
cat > "$app/Contents/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
  <key>CFBundleExecutable</key><string>gytdlp</string>
  <key>CFBundleName</key><string>gytdlp</string>
  <key>CFBundleDisplayName</key><string>gytdlp</string>
  <key>CFBundleIdentifier</key><string>io.github.hyperlau.gytdlp</string>
  <key>CFBundleVersion</key><string>$version</string>
  <key>CFBundleShortVersionString</key><string>$version</string>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>CFBundleIconFile</key><string>icon.icns</string>
  <key>LSMinimumSystemVersion</key><string>$MACOSX_DEPLOYMENT_TARGET</string>
  <key>NSHighResolutionCapable</key><true/>
</dict></plist>
PLIST
plutil -lint "$app/Contents/Info.plist"
codesign --force --deep --sign - "$app"
codesign --verify --deep --strict "$app"
cp LICENSE README.md README_en.md dist/macos/
ditto -c -k --sequesterRsrc dist/macos dist/gytdlp-macos-universal.zip
