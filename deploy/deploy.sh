#!/bin/bash
# LearnForge AI v2 — Deploy to Hetzner
# Server: 135.181.46.209 (aarch64 / ARM64)
# Port:   9093
#
# Remote layout:
#   /opt/apps/learnforge-v2/api/        # binary + .env + vertex-sa.json
#   /opt/apps/learnforge-v2/frontend/   # static files served by nginx
#   /opt/apps/learnforge-v2/storage/    # uploads / generated media
#
# Auth: reads SSH password from ../operations/ssh-scripts/ssh-209.sh
# (outside this repo). Override with SSH_PASS=... if needed.

set -euo pipefail

REPO_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
SERVER="135.181.46.209"
USER="root"
REMOTE_ROOT="/opt/apps/learnforge-v2"
REMOTE_API="$REMOTE_ROOT/api"
REMOTE_FE="$REMOTE_ROOT/frontend"
BINARY="learnforge-v2-api"

# ── Resolve SSH password ────────────────────────────────────────────────────
if [[ -z "${SSH_PASS:-}" ]]; then
  SSH_SCRIPT="$REPO_ROOT/../../operations/ssh-scripts/ssh-209.sh"
  if [[ -f "$SSH_SCRIPT" ]]; then
    SSH_PASS=$(grep '^PASS=' "$SSH_SCRIPT" | head -1 | cut -d'"' -f2)
  fi
fi
if [[ -z "${SSH_PASS:-}" ]]; then
  echo "ERROR: SSH_PASS is not set and ssh-209.sh was not found."
  echo "       Export SSH_PASS=... or place the operations/ssh-scripts/ repo alongside this one."
  exit 1
fi
command -v sshpass >/dev/null || { echo "ERROR: sshpass is required (brew install sshpass)"; exit 1; }

sh_ssh() { sshpass -p "$SSH_PASS" ssh -o StrictHostKeyChecking=no "$USER@$SERVER" "$@"; }
sh_scp() { sshpass -p "$SSH_PASS" scp -o StrictHostKeyChecking=no "$@"; }

# ── Build ───────────────────────────────────────────────────────────────────
echo "=== Building Go binary (linux/arm64) ==="
cd "$REPO_ROOT/backend"
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -ldflags="-s -w" -o "$BINARY" ./cmd/api
echo "Built: backend/$BINARY ($(ls -lh "$BINARY" | awk '{print $5}'))"

echo ""
echo "=== Building frontend ==="
cd "$REPO_ROOT/app"
VITE_API_URL=https://learnforge-api.isobpms.com npm run build
echo "Frontend built: app/dist"

# ── Stage remote ────────────────────────────────────────────────────────────
echo ""
echo "=== Staging remote layout ==="
sh_ssh "mkdir -p $REMOTE_API $REMOTE_FE $REMOTE_ROOT/storage/documents $REMOTE_ROOT/uploads"

# Confirm .env exists — this script never overwrites it (it holds secrets).
if ! sh_ssh "test -f $REMOTE_API/.env"; then
  echo "ERROR: $REMOTE_API/.env is missing on the server."
  echo "       Create it from deploy/server.env.example before deploying."
  exit 1
fi

# ── Stop service and clear stale binary ─────────────────────────────────────
echo ""
echo "=== Stopping service ==="
sh_ssh "systemctl stop learnforge-v2 2>/dev/null || true; \
        systemctl reset-failed learnforge-v2 2>/dev/null || true; \
        killall $BINARY 2>/dev/null || true; \
        rm -f $REMOTE_API/$BINARY"

# ── Upload binary ───────────────────────────────────────────────────────────
echo ""
echo "=== Uploading binary ==="
cd "$REPO_ROOT/backend"
sh_scp "$BINARY" "$USER@$SERVER:$REMOTE_API/$BINARY"
sh_ssh "chmod +x $REMOTE_API/$BINARY"

# ── Upload frontend (dist contents, not dist/ itself) ───────────────────────
echo ""
echo "=== Uploading frontend ==="
FE_TAR=/tmp/learnforge-fe-$$.tar.gz
tar czf "$FE_TAR" -C "$REPO_ROOT/app/dist" .
sh_scp "$FE_TAR" "$USER@$SERVER:$FE_TAR"
sh_ssh "rm -rf $REMOTE_FE/dist && mkdir -p $REMOTE_FE/dist && \
        tar xzf $FE_TAR -C $REMOTE_FE/dist && rm -f $FE_TAR"
rm -f "$FE_TAR"

# ── Systemd unit (only replace if content differs) ──────────────────────────
echo ""
echo "=== Syncing systemd unit ==="
UNIT_LOCAL="$REPO_ROOT/deploy/learnforge-v2.service"
UNIT_REMOTE=/etc/systemd/system/learnforge-v2.service
if ! sh_ssh "test -f $UNIT_REMOTE" || \
   ! diff -q "$UNIT_LOCAL" <(sh_ssh "cat $UNIT_REMOTE") >/dev/null 2>&1; then
  sh_scp "$UNIT_LOCAL" "$USER@$SERVER:$UNIT_REMOTE"
  sh_ssh "systemctl daemon-reload && systemctl enable learnforge-v2"
fi

# ── Start and verify ────────────────────────────────────────────────────────
echo ""
echo "=== Starting service ==="
sh_ssh "systemctl start learnforge-v2"
sleep 3

if ! sh_ssh "systemctl is-active --quiet learnforge-v2"; then
  echo "ERROR: service failed to start. Recent log:"
  sh_ssh "journalctl -u learnforge-v2 --no-pager -n 30"
  exit 1
fi

echo ""
echo "=== Health check ==="
sh_ssh "curl -sf http://127.0.0.1:9093/healthz" || { echo "health check FAILED"; exit 1; }
echo ""
sh_ssh "journalctl -u learnforge-v2 --no-pager -n 20 | grep -E 'AI chatbot|Vertex AI|DashScope|listening' || true"

echo ""
echo "=== Deploy complete ==="
echo "API: https://learnforge-api.isobpms.com"
echo "App: https://learnforge.isobpms.com"
