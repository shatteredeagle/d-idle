#!/bin/bash
# piercepack differential: pp_run.sh BIN SEED N OUTDIR   (BIN = the fork's test_pierce_miss; run on the worker host)
# d2d side: BIN --pierce-miss SEED N; game.exe side: tools/emu/pp_arrow.py on its C / X lines; prints the S-line mismatches.
set -o pipefail
bin=$1; seed=$2; n=$3; out=$4; here=$(cd "$(dirname "$0")" && pwd); mkdir -p "$out"
source "${D2_EMU_DIR:-$HOME/d2d-lab/emu}/env.sh"
nice -n 19 "$bin" --pierce-miss "$seed" "$n" 2>"$out/d2d.err" | grep -E '^(C|X|S)' > "$out/d2d.txt" || exit 2
bash "$here/run-py.sh" pp_arrow.py "$out/d2d.txt" > "$out/game.txt" 2>"$out/game.err" || exit 3
grep '^S' "$out/d2d.txt" | diff "$out/game.txt" - > "$out/diff.txt"
echo "cases $(grep -c '^C' "$out/d2d.txt") contacts $(grep -c '^S' "$out/d2d.txt") mismatching contacts $(grep -c '^>' "$out/diff.txt")"
