#!/usr/bin/env bash

set -euo pipefail

mkdir -p dist

# Linux release
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
  go build -o dist/pathtick cmd/pathtick/main.go

# Windows release
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 \
  go build -o dist/pathtick.exe cmd/pathtick/main.go

chmod +x dist/pathtick

echo "Builds completed in dist/"

for binary in dist/pathtick dist/pathtick.exe; do
    wc -c < "$binary" | awk -v file="$binary" \
        '{ printf "%-26s %8.2f MB (%.2f MiB)\n", file, $1 / 1000000, $1 / 1048576 }'
done
