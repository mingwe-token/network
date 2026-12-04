#!/usr/bin/env bash
set -euo pipefail
# Run as root after placing compiled binaries, config and Comet home in place.
# This script does NOT initialize/reset genesis, create validator keys, or alter data.
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
install -d -o mingwe -g mingwe /var/lib/mingwe
install -m 0644 "$ROOT/systemd/mingwe-abci.service" /etc/systemd/system/
install -m 0644 "$ROOT/systemd/cometbft.service" /etc/systemd/system/
systemctl daemon-reload
printf '\nInstalled service files. Before enabling, confirm:\n'
printf ' - /opt/mingwe/bin/mingwe-abci exists and is executable\n - /usr/local/bin/cometbft exists and is executable\n - /opt/mingwe/config/genesis.json matches the Comet genesis chain ID\n - /var/lib/mingwe/comet is initialized with the intended validator identity\n - Comet RPC is bound to localhost/private interface; ABCI is localhost-only\n\nThen run:\n  systemctl enable --now mingwe-abci.service cometbft.service\n  systemctl status mingwe-abci.service cometbft.service\n'
