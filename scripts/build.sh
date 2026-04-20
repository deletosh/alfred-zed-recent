#!/usr/bin/env bash
# scripts/build.sh — Build universal binary + package .alfredworkflow
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DIST="$ROOT/dist"
WORKFLOW_DIR="$ROOT/workflow"
NAME="Alfred Zed Recent"
BINARY="zed-recent"

cd "$ROOT"

# Version precedence: explicit env > git tag > "dev"
VERSION="${VERSION:-$(git describe --tags --always 2>/dev/null || echo "dev")}"
echo "Building $NAME $VERSION..."

rm -rf "$DIST"
mkdir -p "$DIST"

# --- compile universal binary ---
echo "  Compiling arm64..."
GOARCH=arm64 GOOS=darwin go build -ldflags="-s -w -X main.version=$VERSION" \
  -o "$DIST/${BINARY}-arm64" ./cmd/zed-recent

echo "  Compiling amd64..."
GOARCH=amd64 GOOS=darwin go build -ldflags="-s -w -X main.version=$VERSION" \
  -o "$DIST/${BINARY}-amd64" ./cmd/zed-recent

echo "  Creating universal binary with lipo..."
lipo -create \
  -output "$DIST/$BINARY" \
  "$DIST/${BINARY}-arm64" \
  "$DIST/${BINARY}-amd64"

rm "$DIST/${BINARY}-arm64" "$DIST/${BINARY}-amd64"
echo "  Binary size: $(du -sh "$DIST/$BINARY" | cut -f1)"

# --- assemble package ---
echo "  Assembling workflow package..."
STAGE=$(mktemp -d)
trap 'rm -rf "$STAGE"' EXIT

cp "$DIST/$BINARY"          "$STAGE/$BINARY"
cp "$WORKFLOW_DIR/info.plist" "$STAGE/info.plist"

# Stamp the release version into the workflow plist (top-level `version` key)
# so Alfred reports the right version in the UI and for update detection.
if [ "$VERSION" != "dev" ]; then
  PLIST_VERSION="${VERSION#v}"  # strip leading "v" if present
  /usr/libexec/PlistBuddy -c "Set :version $PLIST_VERSION" "$STAGE/info.plist"
  echo "  Stamped plist version: $PLIST_VERSION"
fi

if [ -f "$WORKFLOW_DIR/icon.png" ]; then
  cp "$WORKFLOW_DIR/icon.png" "$STAGE/icon.png"
else
  echo "  WARNING: workflow/icon.png not found — workflow will have no icon"
fi

chmod +x "$STAGE/$BINARY"

# --- zip as .alfredworkflow ---
OUTPUT="$DIST/${NAME}.alfredworkflow"
rm -f "$OUTPUT"
(cd "$STAGE" && zip -qj "$OUTPUT" ./*)

SIZE=$(du -sh "$OUTPUT" | cut -f1)
echo ""
echo "  ✓ Built: $OUTPUT ($SIZE)"
echo ""
echo "  Install: open \"$OUTPUT\""
