#!/usr/bin/env bash
# Jalankan backend (Go) + web (Next.js dev) paralel untuk pengembangan real-time.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

echo "Starting backend on :8080 (Swagger: http://localhost:8080/swagger/index.html)"
(cd "$ROOT/backend" && go run ./cmd/api) &
BACK_PID=$!

echo "Starting web on :3000"
(cd "$ROOT/web" && npm run dev) &
WEB_PID=$!

trap 'kill $BACK_PID $WEB_PID 2>/dev/null || true' EXIT INT TERM
wait
