#!/usr/bin/env bash
# Lighthouse (mobile preset), RUNS times per URL (default 3); prints the
# median performance run's scores. Single runs vary a lot on a busy machine.
#   bash scripts/lighthouse.sh http://localhost:4173/ ...
set -euo pipefail
C=$(ls -d ~/.cache/ms-playwright/chromium-*/chrome-linux*/chrome | head -1)
OUT=${OUT:-/tmp/lighthouse}; RUNS=${RUNS:-3}; mkdir -p "$OUT" "$OUT/tmp"
# Under WSL, TMP can name a Windows path, which Chrome then creates here.
export TMPDIR="$OUT/tmp" TMP="$OUT/tmp" TEMP="$OUT/tmp"
for u in "$@"; do
  files=()
  for i in $(seq "$RUNS"); do
    f="$OUT/$(echo "$u" | md5sum | cut -c1-8)-$i.json"
    CHROME_PATH=$C npx -y lighthouse@12 "$u" --quiet --chrome-flags="--headless=new --no-sandbox" --output=json --output-path="$f" ${PRESET:+--preset=$PRESET} >/dev/null 2>&1
    files+=("$f")
  done
  python3 -I - "$u" "${files[@]}" <<'PY'
import json,sys
rs=[json.load(open(f)) for f in sys.argv[2:]]
rs.sort(key=lambda r:r["categories"]["performance"]["score"])
r=rs[len(rs)//2]; a=r["audits"]
print({k:round(v["score"]*100) for k,v in r["categories"].items()}, "perf runs", [round(x["categories"]["performance"]["score"]*100) for x in rs], "TBT", a["total-blocking-time"]["displayValue"], "LCP", a["largest-contentful-paint"]["displayValue"], sys.argv[1][-36:])
PY
done
