#!/usr/bin/env bash
# Prints the CHANGELOG.md section of one version, without its heading.
# Usage: scripts/changelog-section.sh v1.2.3   (or 1.2.3)
# Exits 1 when the version has no section or the section is empty.
set -euo pipefail

VERSION="${1#v}"
FILE="${2:-$(cd "$(dirname "$0")/.." && pwd)/CHANGELOG.md}"

SECTION="$(awk -v ver="$VERSION" '
  /^## \[/ {
    if (found) exit
    if (index($0, "## [" ver "]") == 1) { found = 1; next }
  }
  /^\[[^]]+\]: / { if (found) exit }
  found { print }
' "$FILE")"

# Trim leading and trailing blank lines.
SECTION="$(printf '%s\n' "$SECTION" | sed -e '/./,$!d')"
if [[ -z "${SECTION//[[:space:]]/}" ]]; then
  echo "No CHANGELOG.md section for version $VERSION" >&2
  exit 1
fi
printf '%s\n' "$SECTION"
