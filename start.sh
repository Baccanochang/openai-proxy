#!/bin/bash
set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BINARY="$SCRIPT_DIR/openai-proxy"
PID_FILE="$SCRIPT_DIR/openai-proxy.pid"

if [ ! -f "$BINARY" ]; then
    echo "Error: openai-proxy binary not found. Run ./build.sh first."
    exit 1
fi

if [ -f "$PID_FILE" ]; then
    PID=$(cat "$PID_FILE")
    if kill -0 "$PID" 2>/dev/null; then
        echo "openai-proxy is already running (PID: $PID)"
        exit 0
    else
        echo "Stale PID file found, cleaning up."
        rm -f "$PID_FILE"
    fi
fi

echo "Starting openai-proxy..."
"$BINARY" &
PID=$!
echo "$PID" > "$PID_FILE"
echo "openai-proxy started (PID: $PID)"
