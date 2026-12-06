#!/bin/bash
# usage: cert-driver.sh CLASS ROW SEED...   (runs on the Mac, inside the clean clone)
cls=$1; row=$2; shift 2
R=$HOME/maclab/cert/repo; cd "$R" || exit 2
for s in "$@"; do
  for try in 1 2 3 4 5 6 7 8 9 10 11 12; do
    LABRUN_JOB=cert-$cls-$s-t$try tools/mac/pg-mac.sh --ttl 7200 \
      --env D2D_ENGINE_COMMIT=d7e6d7769aeffc95b19458974d806ed6bf8f3f60 \
      --env "D2D_DATA_VERSION=1.14d Patch_D2.mpq sha256:531bad76d520eea8cb0601bea5a40e1ec52f51fe7b94a6892dc483d18170c607" \
      run -id "$row" -dir "$R/tools/provingground/scenarios" -seed "$s" -parallel 1 > "$HOME/maclab/cert/$cls-$s.try$try.log" 2>&1
    rc=$?
    [ $rc = 75 ] && { sleep 120; continue; }   # host busy, nothing started
    echo "$cls $s rc=$rc try=$try" >> "$HOME/maclab/cert/driver.log"; break
  done
done
echo "$cls done" >> "$HOME/maclab/cert/driver.log"
