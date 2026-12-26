#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
OUT_DIR="${ROOT_DIR}/dist"
mkdir -p "${OUT_DIR}"

echo "==> Building Sonora Android APK inside Docker (no Android Studio needed)..."
DOCKER_BUILDKIT=1 docker build \
  --target export \
  --output "type=local,dest=${OUT_DIR}" \
  -f "${ROOT_DIR}/android/Dockerfile" \
  "${ROOT_DIR}/android"

echo ""
echo "✅ APK built successfully: ${OUT_DIR}/sonora-android.apk"
echo "   Copy it to your Android phone and tap to install (enable 'Install unknown apps')."
