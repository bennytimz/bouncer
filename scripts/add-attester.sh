#!/usr/bin/env bash
# Allows a bot address to attest on the testnet registry. Run with the admin
# key (the registry's deployer); gnokey asks for its password. Testnet only.
#   bash scripts/add-attester.sh <g1 address of the bot key>
set -euo pipefail
export PATH="$HOME/go/bin:$HOME/.local/go/bin:$PATH"

BOT=${1:?usage: add-attester.sh <bot address>}
KEY=${KEY:-bouncer}
ADDR=${ADDR:-g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj}
REMOTE=${REMOTE:-https://rpc.onyx.testnets.gno.land:443}
REGISTRY=${REGISTRY:-gno.land/r/$ADDR/bouncer/v3}

[[ "$BOT" =~ ^g1[02-9ac-hj-np-z]{38}$ ]] || { echo "not a g1 address: $BOT" >&2; exit 2; }

gnokey maketx call -pkgpath "$REGISTRY" -func AddAttester -args "$BOT" \
  -gas-fee 1000000ugnot -gas-wanted 50000000 \
  -broadcast -chainid onyx-1 -remote "$REMOTE" "$KEY"

echo "IsAttester: $(gnokey query vm/qeval -data "$REGISTRY.IsAttester(\"$BOT\")" -remote "$REMOTE" | tail -1)"
