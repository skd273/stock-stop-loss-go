#!/usr/bin/env bash
set -euo pipefail

PROJECT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PLIST_LABEL="com.stockalertgo.monitor"
PLIST_SRC="${PROJECT_DIR}/${PLIST_LABEL}.plist"
PLIST_DEST="${HOME}/Library/LaunchAgents/${PLIST_LABEL}.plist"
BINARY="${PROJECT_DIR}/stock-alert"

echo "==> Building stock-alert-go"
cd "${PROJECT_DIR}"
go build -o "${BINARY}" .

mkdir -p "${HOME}/Library/LaunchAgents"
mkdir -p "${HOME}/Library/Logs"

if launchctl list 2>/dev/null | grep -q "${PLIST_LABEL}"; then
    echo "==> Unloading existing launch agent"
    launchctl unload "${PLIST_DEST}" 2>/dev/null || true
fi

echo "==> Installing launch agent"
cp "${PLIST_SRC}" "${PLIST_DEST}"
launchctl load "${PLIST_DEST}"

echo ""
echo "Installation complete."
echo "  Binary:       ${BINARY}"
echo "  Monitor logs: ${HOME}/Library/Logs/stock-alert-go.log"
echo "  Service:      launchctl list | grep stockalertgo"
echo ""
echo "Commands:"
echo "  Test alert:   ${BINARY} --config ${PROJECT_DIR}/config.yaml --test-alert"
echo "  Single check: ${BINARY} --config ${PROJECT_DIR}/config.yaml --once"
echo "  Stop service: launchctl unload ${PLIST_DEST}"
echo "  Start again:  launchctl load ${PLIST_DEST}"
