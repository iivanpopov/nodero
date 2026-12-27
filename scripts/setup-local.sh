#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
LOCAL_DIR="$ROOT_DIR/.local"
PLAYWRIGHT_DIR="$LOCAL_DIR/playwright"
LIB_DIR="$LOCAL_DIR/lib"

mkdir -p "$PLAYWRIGHT_DIR" "$LIB_DIR"

echo "Installing Playwright browsers into $PLAYWRIGHT_DIR"
PLAYWRIGHT_BROWSERS_PATH="$PLAYWRIGHT_DIR" \
  pnpm --filter @nodero/ui exec playwright install chromium webkit

install_libasound() {
  if [[ -e "$LIB_DIR/libasound.so.2" ]]; then
    return
  fi

  local pkg=""
  if apt-cache show libasound2t64 >/dev/null 2>&1; then
    pkg="libasound2t64"
  elif apt-cache show libasound2 >/dev/null 2>&1; then
    pkg="libasound2"
  else
    echo "Warning: neither libasound2t64 nor libasound2 is available via apt-cache" >&2
    return
  fi

  local tmp_dir
  tmp_dir="$(mktemp -d)"
  trap 'rm -rf "$tmp_dir"' RETURN

  echo "Downloading $pkg into $LIB_DIR"
  (cd "$tmp_dir" && apt-get download "$pkg" >/dev/null)
  dpkg-deb -x "$tmp_dir"/*.deb "$tmp_dir/extract"

  local lib_file
  lib_file="$(find "$tmp_dir/extract" -name 'libasound.so.2*' -type f | head -n 1)"
  if [[ -z "$lib_file" ]]; then
    echo "Warning: libasound.so.2 was not found inside $pkg" >&2
    return
  fi

  cp -a "$lib_file" "$LIB_DIR/"
  ln -sf "$(basename "$lib_file")" "$LIB_DIR/libasound.so.2"
}

if [[ "$(uname -s)" == "Linux" ]]; then
  if ! (command -v ldconfig >/dev/null 2>&1 && ldconfig -p | grep -q "libasound\.so\.2"); then
    if command -v apt-get >/dev/null 2>&1 && command -v dpkg-deb >/dev/null 2>&1; then
      install_libasound
    else
      echo "Warning: libasound.so.2 is missing and apt-get/dpkg-deb are unavailable" >&2
    fi
  fi
fi

echo "Done. Local binaries are ready in $LOCAL_DIR"
