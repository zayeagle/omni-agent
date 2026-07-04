#!/usr/bin/env bash
# Cross-compile omnidev-agent for linux/darwin/windows × amd64/arm64.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

VERSION="0.0.0"
if [[ -f VERSION ]]; then
  VERSION="$(tr -d '\r\n ' < VERSION)"
fi
BUILD_TIME="$(date '+%Y-%m-%d %H:%M:%S')"
SRC="./cmd/omnidev-agent"
OUT="$ROOT/bin"
mkdir -p "$OUT"

build_one() {
  local goos=$1 goarch=$2
  local ext=""
  [[ "$goos" == "windows" ]] && ext=".exe"
  local out="$OUT/omnidev-agent-${goos}-${goarch}${ext}"
  echo "Building ${goos}/${goarch} -> ${out}"
  GOOS="$goos" GOARCH="$goarch" CGO_ENABLED=0 go build \
    -ldflags "-X main.appVersion=${VERSION} -X main.buildTime=${BUILD_TIME}" \
    -o "$out" "$SRC"
}

if [[ "${1:-}" == "--native" ]]; then
  echo "Building native $(go env GOOS)/$(go env GOARCH)..."
  go build -ldflags "-X main.appVersion=${VERSION} -X main.buildTime=${BUILD_TIME}" -o "$OUT/omnidev-agent" "$SRC"
  echo "✔ $OUT/omnidev-agent"
  exit 0
fi

for goos in linux darwin windows; do
  for goarch in amd64 arm64; do
    build_one "$goos" "$goarch"
  done
done

echo ""
echo "✔ All platforms built under $OUT/"
ls -lh "$OUT"/omnidev-agent-* 2>/dev/null || true
