#!/usr/bin/env bash
# Build for every supported OS into dist/. Works in Git Bash, Linux and macOS.
set -euo pipefail
cd "$(dirname "$0")"
for target in windows/amd64 windows/arm64 linux/amd64 linux/arm64 darwin/amd64 darwin/arm64; do
  os=${target%/*} arch=${target#*/} ext=""
  [ "$os" = windows ] && ext=".exe"
  echo "build $target"
  CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath -ldflags="-s -w" -o "dist/go-create-service-$os-$arch$ext" .
done
