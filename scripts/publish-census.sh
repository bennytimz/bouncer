#!/usr/bin/env bash
# Publishes a census summary (bouncer census -out summary.json) to the
# registry's :census page. Aggregate numbers only: the realm stores no
# names. Run with an attester key (the bot's); gnokey asks for its password.
#   bash scripts/publish-census.sh <summary.json>
set -euo pipefail
export PATH="$HOME/go/bin:$HOME/.local/go/bin:$PATH"

SUMMARY=${1:?usage: publish-census.sh <summary.json>}
KEY=${KEY:-bouncer-bot}
ADDR=${ADDR:-g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj}
REMOTE=${REMOTE:-https://rpc.onyx.testnets.gno.land:443}
CHAIN=${CHAIN:-onyx-1}
REGISTRY=${REGISTRY:-gno.land/r/$ADDR/bouncer/v3}

mapfile -t ARGS < <(go run ./cmd/bouncer census args "$SUMMARY")
[[ ${#ARGS[@]} -eq 7 ]] || { echo "expected 7 arguments, got ${#ARGS[@]}" >&2; exit 1; }
CALL=()
for a in "${ARGS[@]}"; do CALL+=(-args "$a"); done

HOMEARG=()
[[ -n ${GNOKEY_HOME:-} ]] && HOMEARG=(-home "$GNOKEY_HOME")
if [[ -n ${BOUNCER_KEY_PASSWORD:-} ]]; then # CI (.github/workflows/census.yml)
  printf '%s\n' "$BOUNCER_KEY_PASSWORD" | gnokey maketx call -pkgpath "$REGISTRY" -func PublishCensus "${CALL[@]}" \
    -gas-fee 1000000ugnot -gas-wanted 50000000 -insecure-password-stdin "${HOMEARG[@]}" \
    -broadcast -chainid "$CHAIN" -remote "$REMOTE" "$KEY"
else
  gnokey maketx call -pkgpath "$REGISTRY" -func PublishCensus "${CALL[@]}" \
    -gas-fee 1000000ugnot -gas-wanted 50000000 "${HOMEARG[@]}" \
    -broadcast -chainid "$CHAIN" -remote "$REMOTE" "$KEY"
fi
echo "Census page: https://latest.testnets.gno.land${REGISTRY#gno.land}:census"
