#!/usr/bin/env bash
# Renders the Homebrew cask (and, with a third argument, the desahogo-cli
# formula) for a release and pushes them to <owner>/homebrew-tap.
# Usage: HOMEBREW_TAP_DEPLOY_KEY="$(cat key)" scripts/update-cask.sh v1.2.3 <dmg-sha256> [<cli-sha256>]
# The deploy key is an SSH key with write access to <owner>/homebrew-tap only.
# The formula installs the CLI from the release tarball
# desahogo-cli-<version>-macos-universal.tar.gz. Running it twice is a no-op.
set -euo pipefail

TAG="$1"
SHA="$2"
CLI_SHA="${3:-}"
VERSION="${TAG#v}"
OWNER="${GITHUB_REPOSITORY_OWNER:-P0ND4}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

KEY="$WORK/deploy_key"
printf '%s\n' "$HOMEBREW_TAP_DEPLOY_KEY" > "$KEY"
chmod 600 "$KEY"
export GIT_SSH_COMMAND="ssh -i $KEY -o IdentitiesOnly=yes -o StrictHostKeyChecking=accept-new"

render() { # render <template> <sha256> <output>
  sed -e "s/__VERSION__/${VERSION}/g" -e "s/__SHA256__/${2}/" -e "s/__OWNER__/${OWNER}/g" "$1" > "$3"
}

git clone --depth 1 "git@github.com:${OWNER}/homebrew-tap.git" "$WORK/tap"
mkdir -p "$WORK/tap/Casks"
render "$ROOT/packaging/homebrew/desahogo.rb.tmpl" "$SHA" "$WORK/tap/Casks/desahogo.rb"
FILES=(Casks/desahogo.rb)
if [[ -n "$CLI_SHA" ]]; then
  mkdir -p "$WORK/tap/Formula"
  render "$ROOT/packaging/homebrew/desahogo-cli.rb.tmpl" "$CLI_SHA" "$WORK/tap/Formula/desahogo-cli.rb"
  FILES+=(Formula/desahogo-cli.rb)
fi

cd "$WORK/tap"
git config user.name "github-actions[bot]"
git config user.email "41898282+github-actions[bot]@users.noreply.github.com"
git add "${FILES[@]}"
if git diff --cached --quiet; then
  echo "Tap already up to date"
  exit 0
fi
git commit -m "desahogo ${VERSION}"
git push origin HEAD:main
