#!/bin/bash
set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PID_FILE="$SCRIPT_DIR/openai-proxy.pid"

if [ ! -f "$PID_FILE" ]; then
    echo "openai-proxy is not running"
    exit 0
fi

PID=$(cat "$PID_FILE")

if ! kill -0 "$PID" 2>/dev/null; then
    echo "openai-proxy is not running (stale PID file)"
    rm -f "$PID_FILE"
    exit 0
fi

echo "Stopping openai-proxy (PID: $PID)..."
kill "$PID"
rm -f "$PID_FILE"
echo "openai-proxy stopped."
