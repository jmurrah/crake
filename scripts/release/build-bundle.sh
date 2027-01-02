#!/usr/bin/env bash
set -euo pipefail

mkdir -p payload dist
name=crake
if [ "$TARGET_OS" = windows ]; then name=crake.exe; fi
go run ./internal/toolchain/releasebuild -os "$TARGET_OS" -arch "$TARGET_ARCH" -output "payload/$name"
asset="dist/crake-${TARGET_OS}-${TARGET_ARCH}"
if [ "$TARGET_OS" = windows ]; then
  zip -j "$asset.zip" "payload/$name"
else
  tar -czf "$asset.tar.gz" -C payload "$name"
fi
