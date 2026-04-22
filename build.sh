#!/bin/bash
set -e

echo "Building openai-proxy..."

if ! command -v go &> /dev/null; then
    echo "Error: Go is not installed or not in PATH"
    exit 1
fi

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

go build -o openai-proxy ./cmd/

echo "Build successful: $(pwd)/openai-proxy"
