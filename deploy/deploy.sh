#!/bin/bash
# LearnForge AI v2 — Deploy to Hetzner
# Server: 135.181.46.209
# Port: 9093 (v2 alongside v1 on 9092)

set -e

SERVER="135.181.46.209"
REMOTE_DIR="/opt/learnforge-v2"
BINARY="learnforge-v2-api"

echo "=== Building Go binary (linux/amd64) ==="
cd "$(dirname "$0")/../backend"
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o "$BINARY" ./cmd/api
echo "Built: $BINARY"

echo ""
echo "=== Building frontend ==="
cd "$(dirname "$0")/../app"
VITE_API_URL=https://learnforge-api.isobpms.com npm run build
echo "Frontend built"

echo ""
echo "=== Deploying to server ==="
cd "$(dirname "$0")/.."

# Create remote directory
ssh root@$SERVER "mkdir -p $REMOTE_DIR/storage/documents $REMOTE_DIR/uploads"

# Stop service if running
ssh root@$SERVER "systemctl stop learnforge-v2 2>/dev/null || true"

# Upload binary
scp "backend/$BINARY" root@$SERVER:$REMOTE_DIR/$BINARY
ssh root@$SERVER "chmod +x $REMOTE_DIR/$BINARY"

# Upload frontend
scp -r app/dist root@$SERVER:$REMOTE_DIR/frontend

# Upload service file
scp deploy/learnforge-v2.service root@$SERVER:/etc/systemd/system/learnforge-v2.service

# Upload .env (only if not exists — don't overwrite secrets)
ssh root@$SERVER "test -f $REMOTE_DIR/.env || echo 'No .env found — please create it!'"

# Reload and start
ssh root@$SERVER "systemctl daemon-reload && systemctl enable learnforge-v2 && systemctl start learnforge-v2"

echo ""
echo "=== Checking health ==="
sleep 2
ssh root@$SERVER "curl -s http://localhost:9093/healthz || echo 'Health check pending...'"

echo ""
echo "=== Deploy complete ==="
echo "API: https://learnforge-api.isobpms.com"
echo "App: https://learnforge.isobpms.com"
