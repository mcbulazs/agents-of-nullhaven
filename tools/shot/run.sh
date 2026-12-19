#!/bin/sh
# Screenshot harness: fresh preview server (own data in .cache/preview), headless Chromium, shots in .cache/shots.
# Needs Docker and a .env. Never touches the dev `app` service or ./data.
set -e
cd "$(dirname "$0")/../.."
rm -rf .cache/preview
mkdir -p .cache/preview .cache/shots
trap 'docker compose --profile tools rm -sf preview >/dev/null 2>&1 || true' EXIT
docker compose --profile tools build preview
TW_TOKEN_LAPTOP=$(docker compose --profile tools run --rm preview token add laptop)
TW_TOKEN_PC=$(docker compose --profile tools run --rm preview token add pc)
export TW_TOKEN_LAPTOP TW_TOKEN_PC
# The 02 factory costs more than a new factory's ₵; the harness buys Circuits itself on the
# Research screen (byhand's assembler switches to circuit), so it gets RP and the parent node.
docker compose --profile tools run --rm preview grant -credits 1000 -rp 27 -research sorter_filters
docker compose --profile tools up -d preview
docker compose --profile tools run --rm -e TW_TOKEN_LAPTOP -e TW_TOKEN_PC -e MODE="${1:-shot}" shot
