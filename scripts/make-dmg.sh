#!/usr/bin/env bash
# Builds the universal Desahogo.app and packages it into dist/Desahogo.dmg.
# Usage: scripts/make-dmg.sh [version]
# Requires: Go, Node, Wails CLI (`go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1`)
# and create-dmg (`brew install create-dmg`).
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
APP_DIR="$ROOT/desahogo_app"
DIST="$ROOT/dist"
VERSION="${1:-dev}"
WAILS="$(command -v wails || echo "$(go env GOPATH)/bin/wails")"

echo "==> Building Desahogo $VERSION (universal)"
cd "$APP_DIR"
"$WAILS" build -platform darwin/universal -clean -trimpath \
  -ldflags "-s -w"

APP="$APP_DIR/build/bin/Desahogo.app"
if [[ "$VERSION" != "dev" ]]; then
  plutil -replace CFBundleShortVersionString -string "${VERSION#v}" "$APP/Contents/Info.plist"
  # CFBundleVersion must be numeric: drop pre-release suffixes like -rc1.
  BUILD_VERSION="${VERSION#v}"
  plutil -replace CFBundleVersion -string "${BUILD_VERSION%%-*}" "$APP/Contents/Info.plist"
fi
# Ad-hoc signature (no Apple Developer account): required to run on Apple Silicon.
codesign --force --deep --sign - "$APP"

echo "==> Packaging DMG"
mkdir -p "$DIST"
rm -f "$DIST/Desahogo.dmg"
STAGE="$(mktemp -d)"
trap 'rm -rf "$STAGE"' EXIT
cp -R "$APP" "$STAGE/"

DMG_ARGS=(
  --volname "Desahogo"
  --volicon "$APP/Contents/Resources/iconfile.icns"
  --window-pos 200 120
  --window-size 600 380
  --icon-size 120
  --icon "Desahogo.app" 150 180
  --hide-extension "Desahogo.app"
  --app-drop-link 450 180
  --hdiutil-retries 10
  --no-internet-enable
)
# The Finder layout step can fail on headless CI runners; fall back to a plain DMG.
if ! create-dmg "${DMG_ARGS[@]}" "$DIST/Desahogo.dmg" "$STAGE"; then
  echo "==> Styled DMG failed, retrying without Finder layout"
  rm -f "$DIST"/Desahogo.dmg "$DIST"/rw.*.dmg
  create-dmg "${DMG_ARGS[@]}" --skip-jenkins "$DIST/Desahogo.dmg" "$STAGE"
fi

(cd "$DIST" && shasum -a 256 Desahogo.dmg | tee Desahogo.dmg.sha256)
echo "==> Done: $DIST/Desahogo.dmg"
