#!/usr/bin/env bash
set -euo pipefail

PLUGIN_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
REPO_ROOT="$(cd "$PLUGIN_DIR/../.." && pwd)"
PLUGIN_ID="$(sed -n 's/.*"id": "\([^"]*\)".*/\1/p' "$PLUGIN_DIR/manifest.json" | head -n 1)"

"$PLUGIN_DIR/scripts/build.sh"

VERSION="$(sed -n 's/.*"version": "\([^"]*\)".*/\1/p' "$PLUGIN_DIR/manifest.json" | head -n 1)"
if [[ -z "$VERSION" ]]; then
  echo "Unable to determine plugin version from manifest.json" >&2
  exit 1
fi

DIST_DIR="$REPO_ROOT/dist"
ARCHIVE="$DIST_DIR/${PLUGIN_ID}-${VERSION}.zip"
mkdir -p "$DIST_DIR"
rm -f "$ARCHIVE" "$ARCHIVE.sha256"

(
  cd "$PLUGIN_DIR"
  zip -q -j "$ARCHIVE" manifest.json plugin.wasm
)

(
  cd "$DIST_DIR"
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$(basename "$ARCHIVE")" > "$(basename "$ARCHIVE").sha256"
  else
    shasum -a 256 "$(basename "$ARCHIVE")" > "$(basename "$ARCHIVE").sha256"
  fi
)

echo "Packaged $ARCHIVE"
