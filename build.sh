#!/bin/bash
# gofastgithub 交叉编译（玩客云 = armv7 32位）
set -e
cd "$(dirname "$0")"
mkdir -p dist

# linux arm32（玩客云/S805 等 armv7 设备）
GOOS=linux GOARCH=arm GOARM=7 go build -trimpath -ldflags="-s -w -X main.version=$(git describe --tags 2>/dev/null || echo dev)" -o dist/gofastgithub_linux-arm .

# linux arm64 / x64（顺手出）
GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o dist/gofastgithub_linux-arm64 .
GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/gofastgithub_linux-amd64 .

ls -la dist/
