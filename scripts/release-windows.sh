#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TARGET="x86_64-pc-windows-gnu"
TAG="${1:-}"
OUT_DIR="$ROOT/dist/windows"
NOTES_FILE="$OUT_DIR/RELEASE_NOTES.md"

if [[ -z "$TAG" ]]; then
  echo "Usage: $0 <tag>  (e.g. v0.1.0)" >&2
  exit 1
fi

echo "1/3 Building master and slave release binaries (${TARGET})..."
(
  cd "$ROOT"
  cargo build --locked --release -p master -p slave --target "$TARGET"
)

echo "2/3 Preparing release artifacts and notes in $OUT_DIR..."
rm -rf "$OUT_DIR"
mkdir -p "$OUT_DIR"
cp "$ROOT/target/$TARGET/release/master.exe" "$OUT_DIR/master.exe"
cp "$ROOT/target/$TARGET/release/slave.exe" "$OUT_DIR/slave.exe"

MASTER_SHA="$(sha256sum "$OUT_DIR/master.exe" | awk '{print $1}')"
SLAVE_SHA="$(sha256sum "$OUT_DIR/slave.exe" | awk '{print $1}')"
MASTER_SIZE="$(du -h "$OUT_DIR/master.exe" | awk '{print $1}')"
SLAVE_SIZE="$(du -h "$OUT_DIR/slave.exe" | awk '{print $1}')"

git -C "$ROOT" fetch --tags --quiet 2>/dev/null || true

if git -C "$ROOT" rev-parse --verify "refs/tags/$TAG" >/dev/null 2>&1; then
  CLIFF_ARGS=(--latest)
else
  CLIFF_ARGS=(--unreleased --tag "$TAG")
fi

{
  echo "### Downloads (Windows x64)"
  echo
  echo "| File | Size | SHA-256 |"
  echo "| --- | --- | --- |"
  echo "| \`master.exe\` | ${MASTER_SIZE} | \`${MASTER_SHA}\` |"
  echo "| \`slave.exe\` | ${SLAVE_SIZE} | \`${SLAVE_SHA}\` |"
  echo
  git-cliff --config "$ROOT/cliff.toml" "${CLIFF_ARGS[@]}"
} > "$NOTES_FILE"

echo "3/3 Publishing GitHub release ${TAG}..."
if gh release view "$TAG" >/dev/null 2>&1; then
  gh release upload "$TAG" "$OUT_DIR/master.exe" "$OUT_DIR/slave.exe" --clobber
  gh release edit "$TAG" --title "$TAG" --notes-file "$NOTES_FILE"
else
  gh release create "$TAG" "$OUT_DIR/master.exe" "$OUT_DIR/slave.exe" --title "$TAG" --notes-file "$NOTES_FILE"
fi

echo "Done: $TAG"
