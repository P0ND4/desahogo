#!/usr/bin/env bash
# Builds the universal (arm64 + x86_64) desahogo command-line binary and packages
# it into dist/desahogo-cli-<version>-macos-universal.tar.gz (+ .sha256).
# Usage: scripts/make-cli.sh [version]   e.g. scripts/make-cli.sh v1.2.3
# Requires: Go and the Xcode command line tools (clang, lipo, codesign).
# It does not need Node, Wails or the frontend build.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
APP_DIR="$ROOT/desahogo_app"
DIST="$ROOT/dist"
VERSION="${1:-dev}"
VERSION="${VERSION#v}"
NAME="desahogo-cli-${VERSION}-macos-universal"
# Same minimum macOS as the cask (Big Sur).
export MACOSX_DEPLOYMENT_TARGET="${MACOSX_DEPLOYMENT_TARGET:-11.0}"

WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

echo "==> Building desahogo CLI $VERSION (universal)"
cd "$APP_DIR"
for arch in arm64 amd64; do
  CGO_ENABLED=1 GOOS=darwin GOARCH="$arch" go build -trimpath \
    -ldflags "-s -w -X main.version=${VERSION}" \
    -o "$WORK/desahogo-$arch" ./cmd/desahogo
done
mkdir -p "$WORK/pkg"
lipo -create -output "$WORK/pkg/desahogo" "$WORK/desahogo-arm64" "$WORK/desahogo-amd64"
# Ad-hoc signature (no Apple Developer account): required to run on Apple Silicon.
codesign --force --sign - "$WORK/pkg/desahogo"
"$WORK/pkg/desahogo" version

echo "==> Packaging $NAME.tar.gz"
mkdir -p "$DIST"
rm -f "$DIST/$NAME.tar.gz" "$DIST/$NAME.tar.gz.sha256"
tar -C "$WORK/pkg" -czf "$DIST/$NAME.tar.gz" desahogo
(cd "$DIST" && shasum -a 256 "$NAME.tar.gz" | tee "$NAME.tar.gz.sha256")
echo "==> Done: $DIST/$NAME.tar.gz"
