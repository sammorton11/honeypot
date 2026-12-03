#!/usr/bin/env bash
# Deploy to the DigitalOcean droplet.
# Usage:
#   ./scripts/deploy.sh           — full deploy (build frontend + sync + restart)
#   ./scripts/deploy.sh --no-build — skip npm build (backend-only change)
set -euo pipefail

SERVER="root@138.68.233.176"
SSH_PORT=4822
REMOTE_DIR="~/honeypot"

BUILD=true
for arg in "$@"; do
    [[ "$arg" == "--no-build" ]] && BUILD=false
done

# Step 1 — build frontend
if $BUILD; then
    echo "==> Building frontend..."
    (cd honeypot-frontend && npm run build)
else
    echo "==> Skipping frontend build"
fi

# Step 2 — sync to server
echo "==> Syncing to server..."
rsync -avz --progress \
    -e "ssh -p ${SSH_PORT}" \
    --exclude '.git' \
    --exclude 'honeypot-frontend/node_modules' \
    --exclude 'honeypot-frontend/src' \
    --exclude 'scripts/deploy.sh' \
    ./ "${SERVER}:${REMOTE_DIR}/"

# Step 3 — restart containers
echo "==> Restarting containers..."
ssh -p "${SSH_PORT}" "${SERVER}" "cd ${REMOTE_DIR} && docker compose up -d --build"

echo ""
echo "Done. Site live at http://138.68.233.176"
