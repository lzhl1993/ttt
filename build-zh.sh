#!/usr/bin/env bash
# Build the Simplified-Chinese build of ttt.
# Requires Go 1.25. Set GOROOT_BIN if go is not on PATH.
set -euo pipefail
cd "$(dirname "$0")"
export PATH="${GOROOT_BIN:-/c/Users/lzhl/tools/go/bin}:$PATH"
VERSION="$(git describe --tags --abbrev=0 2>/dev/null || echo v1.9.0)-zh"
go build -ldflags="-s -w -X main.version=${VERSION} -X github.com/eugenioenko/ttt/internal/i18n.Lang=zh-CN" -o ttt-zh.exe ./cmd/ttt
echo "built: $(pwd)/ttt-zh.exe"
