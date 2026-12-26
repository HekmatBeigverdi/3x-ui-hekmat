#!/usr/bin/env bash
# The same installer handles both fresh installs and safe updates.
set -euo pipefail
[[ $EUID -eq 0 ]] || { echo "Run as root." >&2; exit 1; }
tmp="$(mktemp)"
trap 'rm -f "$tmp"' EXIT
curl -fsSL --retry 3 -o "$tmp" https://raw.githubusercontent.com/HekmatBeigverdi/3x-ui-hekmat/main/install.sh
bash "$tmp" "${1:-}"
