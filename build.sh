#!/bin/bash

# Build script for DeepProbe (dxprobe)
# Builds binaries for all supported platforms

set -e

VERSION="0.1.0"
BUILD_TIME=$(date -u '+%Y-%m-%d_%H:%M:%S')
GIT_COMMIT=$(git rev-parse --short HEAD 2>/dev/null || echo "unknown")

LDFLAGS="-X main.version=${VERSION} -X main.buildTime=${BUILD_TIME} -X main.gitCommit=${GIT_COMMIT}"

echo "Building dxprobe v${VERSION}..."

# Windows
echo "  - windows/amd64"
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags "${LDFLAGS}" -o dist/dxprobe_windows_amd64.exe ./cmd/dxprobe

echo "  - windows/arm64"
CGO_ENABLED=0 GOOS=windows GOARCH=arm64 go build -ldflags "${LDFLAGS}" -o dist/dxprobe_windows_arm64.exe ./cmd/dxprobe

# Linux
echo "  - linux/amd64"
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags "${LDFLAGS}" -o dist/dxprobe_linux_amd64 ./cmd/dxprobe

echo "  - linux/arm64"
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -ldflags "${LDFLAGS}" -o dist/dxprobe_linux_arm64 ./cmd/dxprobe

# macOS
echo "  - darwin/amd64"
CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -ldflags "${LDFLAGS}" -o dist/dxprobe_darwin_amd64 ./cmd/dxprobe

echo "  - darwin/arm64"
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -ldflags "${LDFLAGS}" -o dist/dxprobe_darwin_arm64 ./cmd/dxprobe

echo "Build complete! Binaries are in dist/ directory"
ls -lh dist/
