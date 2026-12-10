#!/usr/bin/env bash
set -euo pipefail
here="$(cd -- "$(dirname -- "$0")" && pwd)"
mkdir -p "$here/dist"
cd "$here/Quellcode"
go test -race ./...
for arch in amd64 arm64; do
  CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -trimpath -ldflags="-s -w" -o "$here/dist/BatteryLab-linux-$arch" .
done
cd "$here/dist"
sha256sum BatteryLab-linux-* > SHA256SUMS.txt
