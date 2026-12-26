#!/usr/bin/env bash
set -euo pipefail
bash -n install.sh
bash -n update.sh
bash -n x-ui.sh
# Credit and local Go import paths are not runtime links; reject real upstream endpoints.
if git grep -inE 'https?://[^[:space:]"<>]*(mhsanaei/3x-ui|hsanaeii/3x-ui|buymeacoffee.com/mhsanaei|nowpayments.io/donation/hsanaei|t.me/xrayui)|ghcr\.io/mhsanaei/3x-ui|hsanaeii/3x-ui' -- . ':!LICENSE' ':!scripts/check-distribution.sh'; then
    echo "Upstream panel or funding endpoint found. Use the Hekmat repository." >&2
    exit 1
fi
echo "Independent distribution URL and shell syntax checks passed."
