#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")"

if [[ ! -f "main.go" ]]; then
    echo "Error: no se encontró main.go en $(pwd)" >&2
    exit 1
fi

if [[ ! -f "go.mod" ]]; then
    go mod init app-updater
fi

CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o build/launcher main.go
echo "Compilación lista: $(pwd)/build"