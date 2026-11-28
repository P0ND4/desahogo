#!/usr/bin/env bash
# Renders the Homebrew cask for a release and pushes it to <owner>/homebrew-tap.
# Usage: HOMEBREW_TAP_DEPLOY_KEY="$(cat key)" scripts/update-cask.sh v1.2.3 <sha256>
# The deploy key is an SSH key with write access to <owner>/homebrew-tap only.
set -euo pipefail

TAG="$1"
SHA="$2"
VERSION="${TAG#v}"
OWNER="${GITHUB_REPOSITORY_OWNER:-P0ND4}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

KEY="$WORK/deploy_key"
printf '%s\n' "$HOMEBREW_TAP_DEPLOY_KEY" > "$KEY"
chmod 600 "$KEY"
export GIT_SSH_COMMAND="ssh -i $KEY -o IdentitiesOnly=yes -o StrictHostKeyChecking=accept-new"

git clone --depth 1 "git@github.com:${OWNER}/homebrew-tap.git" "$WORK/tap"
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
