#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ENV_FILE="${ENV_FILE:-$ROOT/.env}"
SSH_HOST="${DEPLOY_SSH_HOST:-natvps}"
TAG="${1:-}"
BIN="$ROOT/server/dist/nodero-api-linux-amd64"
REMOTE_DIR="/opt/nodero"
SERVICE_NAME="nodero-api"

if [[ ! -f "$ENV_FILE" ]]; then
  echo "Missing $ENV_FILE" >&2
  exit 1
fi

read_env_var() {
  local key="$1" file="$2" line val
  line="$(grep -E "^${key}=" "$file" | tail -n 1 || true)"
  [[ -n "$line" ]] || return 0
  val="${line#*=}"
  val="${val%$'\r'}"
  if [[ ( "$val" == \"*\" && "$val" == *\" ) || ( "$val" == \'*\' && "$val" == *\' ) ]]; then
    val="${val:1:${#val}-2}"
  fi
  printf '%s' "$val"
}

DB_DSN="$(read_env_var DB_DSN "$ENV_FILE")"
GOOSE_DRIVER="$(read_env_var GOOSE_DRIVER "$ENV_FILE")"
GOOSE_DBSTRING="$(read_env_var GOOSE_DBSTRING "$ENV_FILE")"
GOOSE_MIGRATION_DIR="$(read_env_var GOOSE_MIGRATION_DIR "$ENV_FILE")"
FRONTEND_URL="$(read_env_var FRONTEND_URL "$ENV_FILE")"

: "${DB_DSN:?DB_DSN is required in $ENV_FILE}"
: "${GOOSE_DBSTRING:?GOOSE_DBSTRING is required in $ENV_FILE}"
: "${FRONTEND_URL:?FRONTEND_URL is required in $ENV_FILE}"

if [[ "$GOOSE_DBSTRING" == *"-pooler."* ]]; then
  echo "Refusing to run goose against pooled Neon URL (-pooler). Use the direct endpoint in GOOSE_DBSTRING." >&2
  exit 1
fi

mkdir -p "$(dirname "$BIN")"

echo "1/4 Building linux/amd64 static binary..."
(
  cd "$ROOT/server"
  CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-s -w" -o "$BIN" ./cmd/api
)

echo "2/4 Validating and applying goose migrations..."
(
  cd "$ROOT/server"
  GOOSE_DRIVER="${GOOSE_DRIVER:-postgres}" \
    GOOSE_DBSTRING="$GOOSE_DBSTRING" \
    GOOSE_MIGRATION_DIR="${GOOSE_MIGRATION_DIR:-migrations}" \
    goose -env=none validate
  GOOSE_DRIVER="${GOOSE_DRIVER:-postgres}" \
    GOOSE_DBSTRING="$GOOSE_DBSTRING" \
    GOOSE_MIGRATION_DIR="${GOOSE_MIGRATION_DIR:-migrations}" \
    goose -env=none up
  GOOSE_DRIVER="${GOOSE_DRIVER:-postgres}" \
    GOOSE_DBSTRING="$GOOSE_DBSTRING" \
    GOOSE_MIGRATION_DIR="${GOOSE_MIGRATION_DIR:-migrations}" \
    goose -env=none status
)

echo "3/4 Deploying binary and systemd config to ${SSH_HOST}..."
TMP_ENV="$(mktemp)"
trap 'rm -f "$TMP_ENV"' EXIT
grep -vE '^(GOOSE_|VITE_|MASTER_PORT=|SLAVE_PORT=|WEB_PORT=|ENV=)' "$ENV_FILE" > "$TMP_ENV"

ssh "$SSH_HOST" "mkdir -p '$REMOTE_DIR' /etc/nodero"
scp "$TMP_ENV" "${SSH_HOST}:/etc/nodero/api.env.new"
scp "$BIN" "${SSH_HOST}:${REMOTE_DIR}/${SERVICE_NAME}.new"

ssh "$SSH_HOST" bash -s <<'EOF'
set -euo pipefail

if ! id -u nodero >/dev/null 2>&1; then
  useradd --system --no-create-home --shell /usr/sbin/nologin nodero
fi

chown root:nodero /etc/nodero/api.env.new
chmod 640 /etc/nodero/api.env.new
mv -f /etc/nodero/api.env.new /etc/nodero/api.env

cat > /etc/systemd/system/nodero-api.service <<'UNIT'
[Unit]
Description=Nodero API
After=network-online.target
Wants=network-online.target

[Service]
User=nodero
Group=nodero
WorkingDirectory=/opt/nodero
EnvironmentFile=/etc/nodero/api.env
LogsDirectory=nodero
ExecStart=/opt/nodero/nodero-api
Restart=always
RestartSec=3
TimeoutStopSec=15
MemoryMax=256M

[Install]
WantedBy=multi-user.target
UNIT

cd /opt/nodero
chmod 755 nodero-api.new
if [ -f nodero-api ]; then
  cp -p nodero-api nodero-api.prev
fi
mv -f nodero-api.new nodero-api

systemctl daemon-reload
systemctl enable nodero-api >/dev/null 2>&1 || true
systemctl restart nodero-api
sleep 2

if ! systemctl is-active --quiet nodero-api; then
  echo "nodero-api failed to start, rolling back..." >&2
  if [ -f nodero-api.prev ]; then
    mv -f nodero-api.prev nodero-api
    systemctl restart nodero-api
  fi
  journalctl -u nodero-api -n 50 --no-pager >&2 || true
  exit 1
fi

systemctl status nodero-api --no-pager --lines=5
EOF

if [[ -n "$TAG" ]]; then
  echo "4/4 Publishing GitHub release $TAG..."
  if gh release view "$TAG" >/dev/null 2>&1; then
    gh release upload "$TAG" "$BIN" --clobber
  else
    gh release create "$TAG" "$BIN" --generate-notes
  fi
else
  echo "4/4 No tag passed, skipping GitHub release."
fi

echo "Done."
