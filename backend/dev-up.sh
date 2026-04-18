#!/usr/bin/env bash
# dev-up.sh — start the LearnForge backend locally with Qwen + Vertex wired in.
#
# Usage:
#   export DASHSCOPE_API_KEY=sk-...
#   ./dev-up.sh
#
# Optional overrides (defaults in brackets):
#   DATABASE_URL  [postgres://$USER@localhost:5432/learnforge?sslmode=disable]
#   PORT          [9093]
#   VERTEX_CREDENTIALS_FILE  [the canvas-syntax SA file in CLIProxyAPI]
#   VERTEX_VEO_MODEL         [veo-2.0-generate-001]
#   VERTEX_IMAGEN_MODEL      [imagen-3.0-generate-002]

set -euo pipefail

cd "$(dirname "$0")"

: "${DASHSCOPE_API_KEY:?Set DASHSCOPE_API_KEY before running}"

export DATABASE_URL="${DATABASE_URL:-postgres://$USER@localhost:5432/learnforge?sslmode=disable}"
export JWT_SECRET="${JWT_SECRET:-learnforge-dev-secret}"
export PORT="${PORT:-9093}"
export LOCAL_STORAGE_PATH="${LOCAL_STORAGE_PATH:-./storage}"
export VERTEX_CREDENTIALS_FILE="${VERTEX_CREDENTIALS_FILE:-/Volumes/T7Shield/Work2026/CLIProxyAPI/meralzubaricanzub23539-vertex-canvas-syntax-492106-f4-d5a5fce5078b.json}"

# Ensure DB exists + pgcrypto extension is enabled (needed by migration 007).
if ! psql -lqt 2>/dev/null | cut -d'|' -f1 | grep -qw "$(echo "$DATABASE_URL" | sed -E 's|.*/([^?]+).*|\1|')"; then
  echo "Creating database $(echo "$DATABASE_URL" | sed -E 's|.*/([^?]+).*|\1|')..."
  createdb "$(echo "$DATABASE_URL" | sed -E 's|.*/([^?]+).*|\1|')"
fi
psql "$DATABASE_URL" -c "CREATE EXTENSION IF NOT EXISTS pgcrypto;" >/dev/null

# Free the port if a previous run is hanging.
if lsof -ti:"$PORT" >/dev/null 2>&1; then
  echo "Killing previous process on :$PORT"
  lsof -ti:"$PORT" | xargs kill 2>/dev/null || true
  sleep 1
fi

echo "Building binary..."
go build -o ./bin/learnforge-api ./cmd/api

echo "Starting LearnForge on :$PORT (Vertex SA: $VERTEX_CREDENTIALS_FILE)"
exec ./bin/learnforge-api
