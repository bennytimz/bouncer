#!/usr/bin/env bash
# Deploys the registry (bouncer/v3), the demo vaults, the Training Grounds
# and the lending desk to the Onyx testnet (onyx-1).
# gnokey asks for the key password once per package. Testnet only.
set -euo pipefail
export PATH="$HOME/go/bin:$HOME/.local/go/bin:$PATH"

KEY=${KEY:-bouncer}
ADDR=${ADDR:-g19wmd95cwm3s0w0c5592tgu3zh4zgrtlggvugnj}
REMOTE=${REMOTE:-https://rpc.onyx.testnets.gno.land:443}
CHAIN=onyx-1
cd "$(dirname "$0")/.."

# dir pkgpath max-deposit [needs: a package that must be live first]
PKGS=(
  "realms/p/bouncer/badge/v0 gno.land/p/$ADDR/bouncer/badge/v0 2000000ugnot"
  "realms/r/bouncer/v3 gno.land/r/$ADDR/bouncer/v3 20000000ugnot"
  "demo/vault/v1 gno.land/r/$ADDR/vault/v1 5000000ugnot"
  "demo/vault/v2 gno.land/r/$ADDR/vault/v2 5000000ugnot"
  "realms/r/bouncer/grounds/b01 gno.land/r/$ADDR/bouncer/grounds/b01 5000000ugnot"
  "realms/r/bouncer/grounds/b05 gno.land/r/$ADDR/bouncer/grounds/b05 5000000ugnot"
  "realms/r/bouncer/grounds gno.land/r/$ADDR/bouncer/grounds 5000000ugnot"
  "demo/lending/v2 gno.land/r/$ADDR/lending/v2 5000000ugnot gno.land/r/$ADDR/bouncer/v3"
)

for p in "${PKGS[@]}"; do
  read -r dir path deposit needs <<<"$p"
  status=$(gnokey query vm/qpkgmeta_json -data "$path" -remote "$REMOTE" 2>/dev/null | grep -o '"status":"[a-z]*"' | cut -d'"' -f4 || true)
  if [ -n "${needs:-}" ] && [ "$status" != "live" ] && [ "$status" != "inert" ]; then
    nstatus=$(gnokey query vm/qpkgmeta_json -data "$needs" -remote "$REMOTE" 2>/dev/null | grep -o '"status":"[a-z]*"' | cut -d'"' -f4 || true)
    if [ "$nstatus" != "live" ]; then
      echo "== $path needs $needs live (it is ${nstatus:-absent}); run this script again later"
      continue
    fi
  fi
  if [ "$status" = "live" ] || [ "$status" = "inert" ]; then
    # A parked (inert) path is waiting for the approver. Resubmitting would
    # replace the parked code and restart review, so it is never automatic.
    echo "== $path is already $status, skipping"
    continue
  fi
  echo "== deploying $path"
  gnokey maketx addpkg \
    -pkgdir "$dir" -pkgpath "$path" \
    -gas-fee 1000000ugnot -gas-wanted 300000000 -max-deposit "$deposit" \
    -broadcast -chainid "$CHAIN" -remote "$REMOTE" "$KEY"
done

echo "== status (onyx parks deploys until its approver enables them; this can take an hour or more)"
sleep 10
for p in "${PKGS[@]}"; do
  read -r _ path _ <<<"$p"
  echo "$path: $(gnokey query vm/qpkgmeta_json -data "$path" -remote "$REMOTE" 2>&1 | grep -o '"status":"[a-z]*"' || echo unknown)"
done
echo "Approver verdicts: https://gpas.onyx.testnets.gno.land/?path=<pkgpath>"
