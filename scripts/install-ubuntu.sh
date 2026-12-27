#!/usr/bin/env bash
set -euo pipefail

# Sonora Bare-Metal Installer for Fresh Ubuntu Server (22.04 / 24.04 / 26.04)
# Usage: sudo ./scripts/install-ubuntu.sh [/path/to/music]

if [[ $EUID -ne 0 ]]; then
  echo "Please run as root (e.g., sudo $0 /srv/music)"
  exit 1
fi

MUSIC_DIR="${1:-/srv/music}"
DATA_DIR="/var/lib/sonora"
CONFIG_DIR="/etc/sonora"
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

echo "==> Installing system dependencies (ffmpeg, curl, ca-certificates)..."
apt-get update
apt-get install -y ffmpeg curl ca-certificates

# Build Sonora binary if a prebuilt binary isn't already in ./dist/sonora
BIN_PATH="${ROOT_DIR}/dist/sonora"
if [[ ! -x "${BIN_PATH}" ]]; then
  echo "==> Building Sonora from source..."
  # Install Node 22 & Go 1.24 if missing
  if ! command -v node >/dev/null 2>&1; then
    curl -fsSL https://deb.nodesource.com/setup_22.x | bash -
    apt-get install -y nodejs
  fi
  if ! command -v go >/dev/null 2>&1; then
    ARCH="$(dpkg --print-architecture)"
    curl -fsSL "https://go.dev/dl/go1.26.12.linux-${ARCH}.tar.gz" -o /tmp/go.tar.gz
    rm -rf /usr/local/go && tar -C /usr/local -xzf /tmp/go.tar.gz
    rm /tmp/go.tar.gz
    export PATH="/usr/local/go/bin:${PATH}"
  fi

  echo "==> Building React Web UI..."
  (cd "${ROOT_DIR}/web" && npm install && npm run build)

  echo "==> Compiling static Go server binary..."
  mkdir -p "${ROOT_DIR}/dist"
  (cd "${ROOT_DIR}" && go mod tidy && CGO_ENABLED=0 go build -ldflags="-s -w" -o "${BIN_PATH}" ./cmd/sonora)
fi

echo "==> Creating sonora system user and directories..."
id -u sonora >/dev/null 2>&1 || useradd --system --home-dir "${DATA_DIR}" --shell /usr/sbin/nologin sonora
mkdir -p "${MUSIC_DIR}" "${DATA_DIR}" "${CONFIG_DIR}"
chown -R sonora:sonora "${DATA_DIR}"

install -m 0755 "${BIN_PATH}" /usr/local/bin/sonora

if [[ ! -f "${CONFIG_DIR}/sonora.env" ]]; then
  cat > "${CONFIG_DIR}/sonora.env" <<EOF
SONORA_HOST=0.0.0.0
SONORA_PORT=4533
SONORA_MUSIC_DIR=${MUSIC_DIR}
SONORA_DATA_DIR=${DATA_DIR}
SONORA_ENABLE_ENRICHMENT=true
SONORA_SCAN_INTERVAL_MIN=30
SONORA_WATCH_MUSIC_DIR=true
EOF
  chmod 0640 "${CONFIG_DIR}/sonora.env"
  chown root:sonora "${CONFIG_DIR}/sonora.env"
fi

cat > /etc/systemd/system/sonora.service <<'EOF'
[Unit]
Description=Sonora Personal Music Streaming Server
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=sonora
Group=sonora
EnvironmentFile=/etc/sonora/sonora.env
ExecStart=/usr/local/bin/sonora
Restart=on-failure
RestartSec=5
NoNewPrivileges=true
ProtectSystem=strict
ReadWritePaths=/var/lib/sonora
ProtectHome=read-only
PrivateTmp=true

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
systemctl enable --now sonora

IP_ADDR="$(hostname -I | awk '{print $1}')"
echo ""
echo "✅ Sonora is installed and running!"
echo "   Web UI:      http://${IP_ADDR:-localhost}:4533"
echo "   Music dir:   ${MUSIC_DIR}"
echo "   Config file: ${CONFIG_DIR}/sonora.env"
echo "   Logs:        journalctl -u sonora -f"
