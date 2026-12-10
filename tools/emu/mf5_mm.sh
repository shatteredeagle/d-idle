#!/bin/bash
# mf5 (card act5fid): the monster missile record oracle (mm_diff.py, card missilediff) for the Act 5 shooter rows instead of Acts 1 / 2.
#   mf5_mm.sh TREE BUILD OUT TABLES [N] [SEED]   (needs BUILD/tests/test_monster_missile: ninja test_monster_missile; TABLES = monstats, missiles, levels as am_env.sh table prints them)
. "${D2_EMU_DIR:-$HOME/d2d-lab/emu}/env.sh"
here=$(cd "$(dirname "$0")" && pwd)
TREE=${1:?tree}; B=${2:?build}; OUT=${3:?out}; TAB=${4:?tables}; N=${5:-300}; SEED=${6:-20261206}
W=$OUT/tree/tools/emu; [ -d "$W" ] || { echo "run mf5_oracles.sh first (it builds the tree copy)"; exit 2; }
# Act 5 rows instead of Acts 1 / 2. The head's test prints poison as a trailing `P MIN MAX LEN` group (per frame in 256ths, frames) where the
# 2026-11 cmp reads an element group `3 MIN MAX LEN` of the totals ((min x len) >> 8): translated here. A row name with spaces
# (`ancient throwing axe`, the Ancient Barbarian 2's MissA1) cannot be a case-line word: those cases are cut and counted as untested.
sed -e 's/in (0, 1) and l.get("Name")/in (4,) and l.get("Name")/' "$here/mm_diff.py" > "$W/mm_diff5.py"
python3 -I - "$W/mm_diff5.py" <<'P'
import sys
p = sys.argv[1]
s = open(p).read()
old = "        f = l.split()\n        if len(f) >= 3 and f[0].isdigit(): dl[int(f[0])] = [int(v) for v in f[1:]]"
new = ("        f = l.split()\n"
       "        if 'P' in f:\n"
       "            i = f.index('P'); lo, hi, ln = (int(v) for v in f[i + 1:i + 4]); f = f[:i] + ['3', str((lo * ln) >> 8), str((hi * ln) >> 8), str(ln)]\n"
       "        if len(f) >= 3 and f[0].isdigit(): dl[int(f[0])] = [int(v) for v in f[1:]]")
assert old in s
open(p, 'w').write(s.replace(old, new))
P
cp "$here/mm_launch.py" "$W/mm_launch.py"
export PYTHONPATH="$W:$EMU" D2_MPQ_DIR
cd "$W"
mkdir -p "$OUT/mm"
nice -n 19 "$PY" mm_diff5.py game "$TAB" "$N" "$SEED" "$OUT/mm" > "$OUT/mm_game.log" 2>&1; tail -3 "$OUT/mm_game.log"
python3 -I - "$OUT/mm" <<'P'
import sys, os
d = sys.argv[1]
keep = set()
rows = []
for l in open(d + "/cases.txt"):
    f = l.split()
    if len(f) == 12:
        rows.append(l)
open(d + "/cases_ok.txt", "w").writelines(rows)
ids = {l.split()[0] for l in rows}
g = [l for l in open(d + "/game.tsv") if l.split("\t")[0] in ids]
open(d + "/game_all.tsv", "w").writelines(open(d + "/game.tsv").readlines())
open(d + "/game.tsv", "w").writelines(g)
print("cases kept", len(rows), "of", sum(1 for _ in open(d + "/cases.txt")))
P
"$B/tests/test_monster_missile" --monster-missile "$OUT/mm/cases_ok.txt" > "$OUT/mm/d2d.txt" 2> "$OUT/mm_d2d.err"
nice -n 19 "$PY" mm_diff5.py cmp "$OUT/mm" "$OUT/mm/d2d.txt" 2>&1 | tail -12
