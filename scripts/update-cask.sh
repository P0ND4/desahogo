#!/usr/bin/env bash
# Renders the Homebrew cask for a release and pushes it to <owner>/homebrew-tap.
# Usage: HOMEBREW_TAP_TOKEN=... scripts/update-cask.sh v1.2.3 <sha256>
set -euo pipefail

TAG="$1"
SHA="$2"
VERSION="${TAG#v}"
OWNER="${GITHUB_REPOSITORY_OWNER:-P0ND4}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

git clone --depth 1 "https://x-access-token:${HOMEBREW_TAP_TOKEN}@github.com/${OWNER}/homebrew-tap.git" "$WORK/tap"
mkdir -p "$WORK/tap/Casks"
sed -e "s/__VERSION__/${VERSION}/" -e "s/__SHA256__/${SHA}/" -e "s/__OWNER__/${OWNER}/g" \
  "$ROOT/packaging/homebrew/desahogo.rb.tmpl" > "$WORK/tap/Casks/desahogo.rb"

cd "$WORK/tap"
git config user.name "github-actions[bot]"
git config user.email "41898282+github-actions[bot]@users.noreply.github.com"
git add Casks/desahogo.rb
if git diff --cached --quiet; then
  echo "Cask already up to date"
  exit 0
fi
git commit -m "desahogo ${VERSION}"
git push origin HEAD:main
