#!/bin/bash
# mf5 (card act5fid): the class-wide cadence and stats oracles, restricted or checked for the Act 5 rows. Worker host, nice 19.
#   mf5_oracles.sh TREE BUILD OUT TABLES   (TREE = fork worktree, BUILD = its cmake build dir with tests/test_mode_rates, test_boss_level,
#   test_combat built (cmake -DD2D_BUILD_TESTS=ON -DD2D_BUILD_APPS=ON; ninja test_mode_rates test_boss_level test_combat), OUT = scratch,
#   TABLES = a dir holding monstats.txt and levels.txt as `tools/emu/am_env.sh table NAME` prints them)
# 1. mode_rates.py: a monster's animation rate per mode, game.exe FUN_00623f50 vs rules::monster_mode_rate; class drawn from the Act 5 rows only (100,000 cases)
# 2. boss_level.py: the boss / champion / unique / superunique / minion level, life, defence, exp, to-hit, damage (FUN_00573cb0 / 005a2120 / 005a4f50),
#    every MonStats row x difficulty x kind then 100,000 random (Act 5 rows are inside)
# 3. hit_len.py: get-hit length, FUN_005a7c20 family vs test_combat --get-hit-length (class independent: AnimData speed x frames), 100,000 cases
set -e
. "${D2_EMU_DIR:-$HOME/d2d-lab/emu}/env.sh"
TREE=${1:?tree}; B=${2:?build}; OUT=${3:?out}; TAB=${4:?tables}; SEED=${SEED:-20261206}
mkdir -p "$OUT/tree/tools" "$OUT/tree/build/tools/mpq-cat"
rm -rf "$OUT/tree/tools/emu"; cp -r "$TREE/tools/emu" "$OUT/tree/tools/emu"     # a copy: the scripts find mpq-cat at ../../build/tools/mpq-cat
ln -sf "$MPQCAT" "$OUT/tree/build/tools/mpq-cat/mpq-cat"
for d in "$TREE"/*; do n=$(basename "$d"); case $n in tools|build) ;; *) ln -sfn "$d" "$OUT/tree/$n" ;; esac; done
H=$OUT/tree/tools/emu; cd "$EMU"
export PYTHONPATH="$H:$EMU" D2_MPQ_DIR
python3 -I - "$TAB" "$OUT" <<'P'
import csv, sys
tab, out = sys.argv[1:3]
rows = list(csv.reader(open(tab + "/monstats.txt", encoding="latin1"), delimiter="\t"))
ids = [r[0] for r in rows[1:] if r and r[0] not in ("", "Expansion")]
lv = list(csv.reader(open(tab + "/levels.txt", encoding="latin1"), delimiter="\t"))
h = lv[0]
used = set()
for r in lv[1:]:
    d = dict(zip(h, r))
    if d.get("Act") == "4":
        for p in ("mon", "nmon", "umon"):
            for i in range(1, 11):
                v = d.get(f"{p}{i}", "")
                if v and v != "0": used.add(v)
extra = {"nihlathakboss", "ancientstatue1", "ancientstatue2", "ancientstatue3", "baalthrone", "baalcrab", "baalclone", "baaltaunt",
         "baaltentacle1", "baaltentacle2", "baaltentacle3", "baaltentacle4", "baaltentacle5", "baalminion1", "baalminion2", "baalminion3",
         "baalhighpriest", "venomlord", "fallenshaman5", "unraveler5"}
sel = sorted(i for i, name in enumerate(ids) if name in used or name in extra)
open(out + "/act5_rows.txt", "w").write(" ".join(map(str, sel)) + "\n")
print("act5 rows", len(sel), "of", len(ids))
P
nice -n 19 "$PY" "$H/mode_rates.py" gen 600000 "$SEED" | python3 -I -c "
import sys
rows = set(map(int, open('$OUT/act5_rows.txt').read().split()))
n = 0
for line in sys.stdin:
    if int(line.split()[0]) in rows:
        print(line, end=''); n += 1
        if n == 100000: break
" > "$OUT/mr_cases.txt"
nice -n 19 "$PY" "$H/mode_rates.py" game < "$OUT/mr_cases.txt" > "$OUT/mr_game.txt"
"$B/tests/test_mode_rates" --mode-rates < "$OUT/mr_cases.txt" | grep ' | ' > "$OUT/mr_d2d.txt" || true
echo "mode_rates: $(wc -l < "$OUT/mr_cases.txt") cases"; nice -n 19 "$PY" "$H/mode_rates.py" compare "$OUT/mr_game.txt" "$OUT/mr_d2d.txt" || true
nice -n 19 "$PY" "$H/boss_level.py" gen 100000 "$SEED" > "$OUT/bl_cases.tsv"
nice -n 19 "$PY" "$H/boss_level.py" game "$OUT/bl_cases.tsv" > "$OUT/bl_game.tsv"
"$B/tests/test_boss_level" --boss-level "$OUT/bl_cases.tsv" > "$OUT/bl_d2d.tsv" || true
echo "boss_level: $(wc -l < "$OUT/bl_cases.tsv") cases"; nice -n 19 "$PY" "$H/boss_level.py" compare "$OUT/bl_cases.tsv" "$OUT/bl_game.tsv" "$OUT/bl_d2d.tsv" > "$OUT/bl_compare.txt" || true; tail -15 "$OUT/bl_compare.txt"
nice -n 19 "$PY" "$H/hit_len.py" gen 100000 "$SEED" > "$OUT/hl_cases.tsv"
nice -n 19 "$PY" "$H/hit_len.py" game "$OUT/hl_cases.tsv" > "$OUT/hl_game.tsv"
"$B/tests/test_combat" --get-hit-length < "$OUT/hl_cases.tsv" > "$OUT/hl_d2d.tsv" || true
echo "hit_len:"; nice -n 19 "$PY" "$H/hit_len.py" compare "$OUT/hl_game.tsv" "$OUT/hl_d2d.tsv" "$OUT/hl_cases.tsv" | tail -3
