#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TARGET="x86_64-pc-windows-gnu"
TAG="${1:-}"
OUT_DIR="$ROOT/dist/windows"

if [[ -z "$TAG" ]]; then
  echo "Usage: $0 <tag>  (e.g. v0.1.0)" >&2
  exit 1
fi

echo "1/3 Building master and slave release binaries (${TARGET})..."
(
  cd "$ROOT"
  cargo build --locked --release -p master -p slave --target "$TARGET"
)

echo "2/3 Preparing release artifacts in $OUT_DIR..."
rm -rf "$OUT_DIR"
mkdir -p "$OUT_DIR"
cp "$ROOT/target/$TARGET/release/master.exe" "$OUT_DIR/master.exe"
cp "$ROOT/target/$TARGET/release/slave.exe" "$OUT_DIR/slave.exe"
(
  cd "$OUT_DIR"
  sha256sum master.exe slave.exe > SHA256SUMS.txt
)
ls -lh "$OUT_DIR"

echo "3/3 Publishing GitHub release ${TAG}..."
if gh release view "$TAG" >/dev/null 2>&1; then
  gh release upload "$TAG" "$OUT_DIR/master.exe" "$OUT_DIR/slave.exe" "$OUT_DIR/SHA256SUMS.txt" --clobber
else
  gh release create "$TAG" "$OUT_DIR/master.exe" "$OUT_DIR/slave.exe" "$OUT_DIR/SHA256SUMS.txt" --title "$TAG" --generate-notes
fi

echo "Done: $TAG"
