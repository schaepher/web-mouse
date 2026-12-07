#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT"

VERSION="$(sed -n 's/.*appVersion = "\([^"]*\)".*/\1/p' version.go)"
ARCH="${GOARCH:-arm64}"
APP="${APP:-dist/OpenMouth.app}"
CONTENTS="$APP/Contents"

if [[ -z "$VERSION" ]]; then
  echo "could not read version from version.go" >&2
  exit 1
fi

rm -rf "$APP"
mkdir -p "$CONTENTS/MacOS"

CGO_ENABLED=0 GOOS=darwin GOARCH="$ARCH" \
  go build -trimpath -buildvcs=false -ldflags "-s -w" \
  -o "$CONTENTS/MacOS/OpenMouth" .

chmod +x "$CONTENTS/MacOS/OpenMouth"

cat > "$CONTENTS/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleDevelopmentRegion</key>
  <string>zh_CN</string>
  <key>CFBundleDisplayName</key>
  <string>OpenMouth</string>
  <key>CFBundleExecutable</key>
  <string>OpenMouth</string>
  <key>CFBundleIdentifier</key>
  <string>com.schaepher.openmouth</string>
  <key>CFBundleInfoDictionaryVersion</key>
  <string>6.0</string>
  <key>CFBundleName</key>
  <string>OpenMouth</string>
  <key>CFBundlePackageType</key>
  <string>APPL</string>
  <key>CFBundleShortVersionString</key>
  <string>$VERSION</string>
  <key>CFBundleVersion</key>
  <string>$VERSION</string>
  <key>LSMinimumSystemVersion</key>
  <string>11.0</string>
  <key>LSUIElement</key>
  <true/>
  <key>NSHighResolutionCapable</key>
  <true/>
  <key>NSPrincipalClass</key>
  <string>NSApplication</string>
</dict>
</plist>
PLIST

if [[ "$(uname -s)" == "Darwin" ]] && command -v codesign >/dev/null 2>&1; then
  codesign --force --deep --sign - "$APP" >/dev/null 2>&1 || true
fi

echo "Built $APP ($ARCH)"
echo "Move it to /Applications, launch it, then grant Accessibility permission."
