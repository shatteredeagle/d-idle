#!/bin/bash
# Offline test of doorbench.sh with a fake runner (card doorbench). No game, nothing started beyond the fake script.
set -u
here=$(cd "$(dirname "$0")" && pwd); D=$here/doorbench.sh; repo=$(cd "$here/../.." && pwd)
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT; fails=0
ok() { echo "ok   $1"; }; bad() { echo "FAIL $1"; fails=$((fails+1)); }
pin=$(sed -n 's/.*"commit": *"\([0-9a-f]\{8\}\).*/\1/p' "$repo/release/fork-pins.json" | head -1)
: > "$T/d2d.$pin"; chmod +x "$T/d2d.$pin"
# fake run.sh: reads -dir -id -class -seed -out; odd seed = kill (boss_killed ok), seed 7502 = death, seed 7503 = no results (void)
cat > "$T/fakerun" <<'F'
#!/bin/bash
while [ $# -gt 0 ]; do case $1 in -dir) dir=$2;; -id) id=$2;; -class) cls=$2;; -seed) seed=$2;; -out) out=$2;; esac; shift; done
echo "$id $cls $seed $(grep -o '"from_save": *"[^"]*"' "$dir/doorbench.json") $(grep -o '"variant": *"[^"]*"' "$dir/doorbench.json")" >> "$FAKE_CALLS"
[ "$seed" = 7503 ] && exit 1
mkdir -p "$out/r"; k=false; [ $((seed % 2)) = 1 ] && k=true
printf '{"version":"x","results":[{"status":"%s","virtual_min":%s,"asserts":[{"kind":"boss_killed","ok":%s}]}]}\n' "$([ $k = true ] && echo GREEN || echo RED)" "$((seed % 10 + 50))" "$k" > "$out/r/results.json"
{ echo '{"msg":"minute","area":37,"hpMinPct":40}'; echo '{"msg":"minute","area":37,"hpMinPct":70}'; echo '{"msg":"minute","area":3,"hpMinPct":5}'
  [ "$seed" = 7502 ] && echo '{"msg":"character died"}'; } > "$out/r/bot.log"
exit $([ $k = true ] && echo 0 || echo 3)
F
chmod +x "$T/fakerun"
env() { DB_OUT=$T/out PG_D2D_BIN=$T/d2d.$pin DB_RUN_CMD=$T/fakerun FAKE_CALLS=$T/calls "$@"; }
out=$("$D" plan --seeds 2); [ "$(echo "$out" | wc -l)" = 4 ] && echo "$out" | head -1 | grep -q 'sorc-earned-before-andariel-2730 Sorceress baseline 7500' && ok "plan: 2 control keys x baseline x 2 seeds" || bad "plan: $out"
out=$("$D" plan --keys doorbench-x=Sorceress,pal-earned-before-andariel-2628); [ "$(echo "$out" | wc -l)" = 20 ] && ok "plan: explicit key class, default 10 seeds" || bad "plan keys: $out"
out=$("$D" plan --keys doorbench-x 2>&1); rc=$?; [ $rc = 2 ] && echo "$out" | grep -q 'class unknown' && ok "key without a class is refused" || bad "no class: $rc $out"
out=$("$D" plan --keys foo=Necromancer 2>&1); rc=$?; [ $rc = 2 ] && echo "$out" | grep -q 'no door bench template row' && ok "class without a template row refused (no silent Sorceress)" || bad "necro: $rc $out"
out=$("$D" plan --variants nosuch 2>&1); rc=$?; [ $rc = 2 ] && echo "$out" | grep -q 'NO-GO: variant' && ok "unknown variant: NO-GO" || bad "variant: $rc $out"
# VARIANT@BLOCK: the variant with another registered seed block
out=$("$D" plan --keys sorc-earned-before-andariel-2730 --variants baseline@slot2); [ "$(echo "$out" | wc -l)" = 10 ] && echo "$out" | head -1 | grep -q 'baseline@slot2 7510$' && echo "$out" | tail -1 | grep -q ' 7519$' && ok "plan baseline@slot2: 10 jobs, seeds 7510-7519" || bad "slot2 plan: $out"
out=$("$D" plan --keys pal-earned-before-andariel-2628 --variants potions-low@slot3); [ "$(echo "$out" | wc -l)" = 10 ] && echo "$out" | head -1 | grep -q ' 7520$' && echo "$out" | tail -1 | grep -q ' 7529$' && ok "plan potions-low@slot3: seeds 7520-7529" || bad "slot3 plan: $out"
out=$("$D" plan --keys sorc-earned-before-andariel-2730 --variants kit-hp4mp4-pk4@slot5); [ "$(echo "$out" | wc -l)" = 20 ] && echo "$out" | head -1 | grep -q ' 13008$' && echo "$out" | tail -1 | grep -q ' 13027$' && ok "plan kit-hp4mp4-pk4@slot5: 20 jobs, seeds 13008-13027 (fresh block)" || bad "slot5 plan: $out"
out=$("$D" plan --variants baseline@slot9 2>&1); rc=$?; [ $rc = 2 ] && echo "$out" | grep -q "NO-GO" && ok "unregistered block refused" || bad "slot9: $rc $out"
out=$("$D" plan --variants baseline@ 2>&1); rc=$?; [ $rc = 2 ] && ok "empty block name refused" || bad "empty block: $rc $out"
out=$(env "$D" run sorc-earned-before-andariel-2730 Sorceress baseline@slot2 7500 2>&1); rc=$?; [ $rc = 2 ] && echo "$out" | grep -q 'NO-GO: seed 7500' && ok "seed of another block refused for baseline@slot2" || bad "cross-block seed: $rc $out"
# seed outside the registered block, and an unregistered register
out=$(env "$D" run sorc-earned-before-andariel-2730 Sorceress baseline 7777 2>&1); rc=$?; [ $rc = 2 ] && echo "$out" | grep -q 'NO-GO: seed 7777' && [ ! -e "$T/calls" ] && ok "seed outside the block: NO-GO, runner never called" || bad "7777: $rc $out"
out=$(PG_D2D_BIN=/x/d2d.deadbeef "$D" run a Sorceress baseline 7500 2>&1); rc=$?; [ $rc = 2 ] && echo "$out" | grep -q 'must be a build of the shipped engine' && ok "engine that is not the pin refused" || bad "engine: $rc $out"
out=$(DB_PAR=7 env "$D" batch --seeds 1 2>&1); rc=$?; [ $rc = 2 ] && echo "$out" | grep -q 'DB_PAR must be 1 to 6' && ok "DB_PAR 7 refused" || bad "par: $rc $out"
# batch: baseline x one key x seeds 7500-7503: 7500 even no-kill, 7501 kill, 7502 died, 7503 void
out=$(DB_PAR=4 env "$D" batch --keys sorc-earned-before-andariel-2730 --seeds 4 2>&1); rc=$?
[ $rc = 0 ] && [ "$(wc -l < "$T/calls")" = 4 ] && grep -q 'doorbench.andariel.sorceress.door.baseline Sorceress 7501 "from_save": "sorc-earned-before-andariel-2730" "variant": "baseline"' "$T/calls" && ok "batch: 4 runs, the row carries the key and the variant" || bad "batch: $rc $(cat "$T/calls") $out"
[ "$(wc -l < "$T/out/results.tsv")" = 4 ] && ok "one result line per run" || bad "results.tsv: $(cat "$T/out/results.tsv")"
grep -q $'^sorc-earned-before-andariel-2730\tSorceress\tbaseline\t7501\tkilled\t1\t0\t60\t51.0' "$T/out/results.tsv" && ok "kill line: life lost 60 (lowest 40 in the lair, area 3 ignored)" || bad "kill line: $(cat "$T/out/results.tsv")"
grep -q $'\t7502\tdied\t0\t1\t100\t' "$T/out/results.tsv" && ok "death line: died, life lost 100" || bad "death line"
grep -q $'\t7503\tvoid\t' "$T/out/results.tsv" && grep -q $'\t7500\ttimeout\t' "$T/out/results.tsv" && ok "no result file = void; red without a kill = timeout" || bad "void/timeout lines"
echo "$out" | grep -qE '^baseline +ALL KEYS +4 +1 +1/3 +1 ' && ok "summary: 4 runs, 1 void, 1 kill of 3 judged, 1 death" || bad "summary: $out"
# resume: a second batch calls the runner for nothing that has an rc line; the void/timeout folders are done too
: > "$T/calls"; env "$D" batch --keys sorc-earned-before-andariel-2730 --seeds 4 >/dev/null 2>&1; [ ! -s "$T/calls" ] && ok "second batch skips finished runs" || bad "resume: $(cat "$T/calls")"
env "$D" summary --json | python3 -I -c 'import json,sys; a=json.load(sys.stdin); assert a[0]["variant"]=="baseline" and a[0]["kills"]==1' && ok "summary --json" || bad "summary json"
# first-fight loss (stop_on boss_killed_or_death): the runner's official.stopped_on makes the line died even with no death line in the log
for c in Sorceress Paladin; do
  rd=$T/loss-$c; mkdir -p "$rd/out/r"; printf 'row doorbench.andariel.x class %s seed 7509 key k-%s variant baseline\nrc 3\n' "$c" "$c" > "$rd/RUN.txt"
  printf '{"results":[{"status":"RED","virtual_min":7.5,"asserts":[{"kind":"boss_killed","ok":false}],"official":{"stopped_on":"first_fight_loss (park) + 90 s"}}]}\n' > "$rd/out/r/results.json"
  echo '{"msg":"minute","area":37,"hpMinPct":55}' > "$rd/out/r/bot.log"
  python3 -I "$here/doorbench.py" record "$rd" | grep -q $'\tbaseline\t7509\tdied\t0\t1\t100\t7.5\tRED\t3$' && ok "first-fight loss ($c): died, deaths 1, kill 0" || bad "loss $c: $(python3 -I "$here/doorbench.py" record "$rd")"
done
python3 -I - "$repo" <<'P' && ok "door rows end on boss_killed_or_death" || bad "door rows stop_on"
import json, sys
for s in json.load(open(sys.argv[1] + "/tools/provingground/scenarios/doorbench.json"))["scenarios"]:
    assert s["budget"]["stop_on"] == "boss_killed_or_death", s["id"]
P
# both classes: the Paladin run uses its own template row
env "$D" run pal-earned-before-andariel-2628 Paladin baseline 7501 >/dev/null 2>&1; grep -q 'doorbench.andariel.paladin.door.baseline Paladin 7501 "from_save": "pal-earned-before-andariel-2628"' "$T/calls" && ok "Paladin row" || bad "paladin: $(cat "$T/calls")"
# the committed rows: every variant is in variants.json and the row's matrix seeds are the registered block
python3 -I - "$repo" <<'P' && ok "committed rows: variant known, matrix seeds = registered block" || bad "committed rows"
import json, sys
r = sys.argv[1]
v = json.load(open(r + "/data/doorbench/variants.json"))["variants"]
reg = json.load(open(r + "/data/seeds/heldout.d/doorbench.json"))["doorbench_andariel"]["seeds"]
for s in json.load(open(r + "/tools/provingground/scenarios/doorbench.json"))["scenarios"]:
    assert s["variant"] in v and s["matrix"]["seeds"] == reg[v[s["variant"]]["seed_block"]], s["id"]
    assert s["trigger"]["knobs"].get("leveler.gearScore") == 1, s["id"]
P
# doorlevers: the two Barbarian lever variants (one-off leave-guard, baregold-door): plan lists them, Apply merges their knobs over trigger.knobs
out=$(env "$D" plan --keys bar-earned-before-andariel-6807=Barbarian --variants baseline,leave-guard,baregold-door 2>&1)
[ "$(echo "$out" | grep -c '^bar-earned-before-andariel-6807 Barbarian ')" = 30 ] && echo "$out" | grep -q ' leave-guard 7500$' && echo "$out" | grep -q ' baregold-door 7509$' && ok "plan: 30 jobs for baseline, leave-guard, baregold-door" || bad "plan levers: $out"
out=$(env "$D" plan --keys sorc-earned-before-andariel-2730 --variants leave-guard,baregold-door 2>&1)
[ "$(echo "$out" | grep -c '^sorc-')" = 0 ] && echo "$out" | grep -q 'only for Barbarian' && ok "lever variants skip a Sorceress key" || bad "lever skip: $out"
python3 -I - "$repo" <<'P' && ok "lever variants: classes Barbarian, knobs added over trigger.knobs" || bad "lever apply"
import json, subprocess, sys
r = sys.argv[1]
v = json.load(open(r + "/data/doorbench/variants.json"))["variants"]
row = [s for s in json.load(open(r + "/tools/provingground/scenarios/doorbench.json"))["scenarios"] if "barbarian" in s["id"]][0]
want = {"leave-guard": {"combat.leaveTime": 1, "bot.castGuardMode": 2}, "baregold-door": {"combat.noPotionHomePct": 70, "town.classSupply": 1}}
assert "ONE-OFF" in v["leave-guard"]["note"]
for name, knobs in want.items():
    assert v[name]["classes"] == ["Barbarian"] and v[name]["seed_block"] == "baseline" and v[name]["knobs"] == knobs, name
    p = subprocess.run(["go", "run", "./cmd/d2scenario", "door-apply", "-variants", r + "/data/doorbench/variants.json", name], input=json.dumps(row), capture_output=True, text=True, cwd=r)
    assert p.returncode == 0, p.stderr
    k = json.loads(p.stdout)["trigger"]["knobs"]
    assert all(k.get(a) == b for a, b in knobs.items()), (name, k)
    assert all(k.get(a) == b for a, b in row["trigger"]["knobs"].items()), (name, "base knobs kept")
P
# barb-door (E3): plan lists 10 jobs per key, Apply merges boss.barbDoor over trigger.knobs
out=$(env "$D" plan --keys bar-earned-before-andariel-6807=Barbarian --variants baseline,barb-door 2>&1)
[ "$(echo "$out" | grep -c '^bar-earned-before-andariel-6807 Barbarian ')" = 20 ] && echo "$out" | grep -q ' barb-door 7500$' && echo "$out" | grep -q ' barb-door 7509$' && ok "plan: 20 jobs for baseline, barb-door" || bad "plan barb-door: $out"
python3 -I - "$repo" <<'P' && ok "barb-door: class Barbarian, boss.barbDoor=1 added over trigger.knobs" || bad "barb-door apply"
import json, subprocess, sys
r = sys.argv[1]
v = json.load(open(r + "/data/doorbench/variants.json"))["variants"]["barb-door"]
row = [s for s in json.load(open(r + "/tools/provingground/scenarios/doorbench.json"))["scenarios"] if "barbarian" in s["id"]][0]
assert v["classes"] == ["Barbarian"] and v["seed_block"] == "baseline" and v["knobs"] == {"boss.barbDoor": 1}
assert "carryAntidotes 8" in v["note"] and "pullMinPct 80" in v["note"]
p = subprocess.run(["go", "run", "./cmd/d2scenario", "door-apply", "-variants", r + "/data/doorbench/variants.json", "barb-door"], input=json.dumps(row), capture_output=True, text=True, cwd=r)
assert p.returncode == 0, p.stderr
k = json.loads(p.stdout)["trigger"]["knobs"]
assert k.get("boss.barbDoor") == 1 and all(k.get(a) == b for a, b in row["trigger"]["knobs"].items())
P
# strong-mace (doorweapon): plan lists 2 jobs for the Barbarian key; door-apply wears two magic Morning Stars rhand/lhand; a Sorceress key is refused
out=$("$D" plan --keys bar-earned-before-andariel-129566=Barbarian --variants strong-mace --seeds 2 2>&1)
[ "$(echo "$out" | grep -c '^bar-earned-before-andariel-129566 Barbarian strong-mace ')" = 2 ] && echo "$out" | grep -q ' strong-mace 7500$' && ok "plan: 2 strong-mace jobs" || bad "plan strong-mace: $out"
out=$("$D" plan --keys sorc-earned-before-andariel-2730 --variants strong-mace 2>&1); rc=$?; echo "$out" | grep -q 'plan skips strong-mace.*only for Barbarian' && ! echo "$out" | grep -q '^sorc-earned-before-andariel-2730 Sorceress strong-mace' && ok "strong-mace skipped for a Sorceress key" || bad "strong-mace sorc: $rc $out"
python3 -I - "$repo" <<'P' && ok "strong-mace: two quality-4 mst worn rhand and lhand, CHEATED provenance, no knob" || bad "strong-mace apply"
import json, subprocess, sys
r = sys.argv[1]
v = json.load(open(r + "/data/doorbench/variants.json"))["variants"]["strong-mace"]
assert v["classes"] == ["Barbarian"] and v["seed_block"] == "baseline" and not v.get("knobs") and "CHEATED" in v["note"]
row = [s for s in json.load(open(r + "/tools/provingground/scenarios/doorbench.json"))["scenarios"] if "barbarian" in s["id"]][0]
row["pre"]["from_save"] = "bar-earned-before-andariel-129566"
p = subprocess.run(["go", "run", "./cmd/d2scenario", "door-apply", "-variants", r + "/data/doorbench/variants.json", "strong-mace"], input=json.dumps(row), capture_output=True, text=True, cwd=r)
assert p.returncode == 0, p.stderr
o = json.loads(p.stdout)
assert [(w["code"], w["slot"], w["quality"]) for w in o["pre"]["worn"]] == [("mst", "rhand", 4), ("mst", "lhand", 4)], o["pre"]
assert "BENCH-ONLY CHEATED" in o["provenance"] and o["pre"]["bench_stage"]
P
# potions-high-clean and strong-mace-clean (doorpotclean): plan lists 2 jobs; door-apply stages clear_kit plus the gives in one variant
out=$("$D" plan --keys bar-earned-before-andariel-129567=Barbarian --variants potions-high-clean,strong-mace-clean --seeds 2 2>&1)
[ "$(echo "$out" | grep -c ' potions-high-clean ')" = 2 ] && [ "$(echo "$out" | grep -c ' strong-mace-clean ')" = 2 ] && echo "$out" | grep -q '^bar-earned-before-andariel-129567 Barbarian potions-high-clean 7500$' && ok "plan: 2 potions-high-clean and 2 strong-mace-clean jobs" || bad "plan clean: $out"
out=$("$D" plan --keys sorc-earned-before-andariel-2730 --variants strong-mace-clean 2>&1); echo "$out" | grep -q 'plan skips strong-mace-clean.*only for Barbarian' && ok "strong-mace-clean skipped for a Sorceress key" || bad "strong-mace-clean sorc: $out"
python3 -I - "$repo" <<'P' && ok "clean variants: clear_kit with belt/pack or worn items in one stage, CHEATED" || bad "clean apply"
import json, subprocess, sys
r = sys.argv[1]
vs = json.load(open(r + "/data/doorbench/variants.json"))["variants"]
row = [s for s in json.load(open(r + "/tools/provingground/scenarios/doorbench.json"))["scenarios"] if "barbarian" in s["id"]][0]
row["pre"]["from_save"] = "bar-earned-before-andariel-129567"
def ap(n):
    p = subprocess.run(["go", "run", "./cmd/d2scenario", "door-apply", "-variants", r + "/data/doorbench/variants.json", n], input=json.dumps(row), capture_output=True, text=True, cwd=r)
    assert p.returncode == 0, p.stderr
    return json.loads(p.stdout)
for n in ("potions-high-clean", "strong-mace-clean"):
    assert "CHEATED" in vs[n]["note"] and not vs[n].get("knobs") and vs[n]["seed_block"] == "baseline"
h = ap("potions-high-clean")["pre"]
assert h["clear_kit"] and h["bench_stage"] and len(h["belt"]) == 8 and [(i["code"], i["count"]) for i in h["pack"]] == [("hp5", 8), ("mp5", 4)], h
assert vs["potions-high"]["stage"]["pack"] == h["pack"] and "clear_kit" not in vs["potions-high"]["stage"]
m = ap("strong-mace-clean")["pre"]
assert m["clear_kit"] and m["bench_stage"] and [(w["code"], w["slot"]) for w in m["worn"]] == [("mst", "rhand"), ("mst", "lhand")], m
P
# noop-a / noop-b (aavars): no-op controls; A/A on the baseline seeds, repeat on slot2; door-apply of noop-a is exactly the baseline row
out=$(env "$D" plan --keys bar-earned-before-andariel-6807=Barbarian --variants baseline,noop-a,noop-b 2>&1)
[ "$(echo "$out" | grep -c '^bar-earned-before-andariel-6807 Barbarian ')" = 30 ] && echo "$out" | grep -q ' noop-a 7500$' && echo "$out" | grep -q ' noop-b 7510$' && echo "$out" | grep -q ' noop-b 7519$' && ! echo "$out" | grep -q ' noop-b 750[0-9]$' && ok "plan: 30 jobs, noop-b on seeds 7510-7519" || bad "plan noop: $out"
python3 -I - "$repo" <<'P' && ok "noop-a applies to exactly the baseline row (only the variant name differs); folders do not collide" || bad "noop apply"
import json, subprocess, sys
r = sys.argv[1]
v = json.load(open(r + "/data/doorbench/variants.json"))["variants"]
for n, blk in (("noop-a", "baseline"), ("noop-b", "slot2")):
    assert v[n]["seed_block"] == blk and not v[n].get("knobs") and not v[n].get("build") and not v[n].get("stage") and "classes" not in v[n], n
    assert "no-op control: identical to baseline" in v[n]["note"], n
row = [s for s in json.load(open(r + "/tools/provingground/scenarios/doorbench.json"))["scenarios"] if "barbarian" in s["id"]][0]
def ap(n):
    p = subprocess.run(["go", "run", "./cmd/d2scenario", "door-apply", "-variants", r + "/data/doorbench/variants.json", n], input=json.dumps(row), capture_output=True, text=True, cwd=r)
    assert p.returncode == 0, p.stderr
    return json.loads(p.stdout)
b, a = ap("baseline"), ap("noop-a")
diff = {k for k in set(a) | set(b) if a.get(k) != b.get(k)}
assert diff <= {"variant", "id"}, diff
for x in (a, b): x.pop("id"); x.pop("variant")
assert a == b, "rows differ beyond id and variant name"
# result folders are KEY-VARIANT-SEED: distinct names for the same key+seed
assert len({"k-%s-7500" % n for n in ("baseline", "noop-a")}) == 2
P
# badvars: the two stronger known-bad controls (no-kit, half-life): 10 jobs each for the Paladin key, and door-apply writes the stage
out=$(env "$D" plan --keys pal-earned-before-andariel-2628=Paladin --variants no-kit,half-life 2>&1)
[ "$(echo "$out" | grep -c '^pal-earned-before-andariel-2628 Paladin no-kit ')" = 10 ] && [ "$(echo "$out" | grep -c '^pal-earned-before-andariel-2628 Paladin half-life ')" = 10 ] && ok "plan: 10 Paladin jobs each for no-kit and half-life" || bad "plan badvars: $out"
python3 -I - "$repo" <<'P' && ok "no-kit writes clear_kit, half-life writes life_pct 50 (bench_stage, Unverified)" || bad "badvars apply"
import json, subprocess, sys
r = sys.argv[1]
row = [s for s in json.load(open(r + "/tools/provingground/scenarios/doorbench.json"))["scenarios"] if "barbarian" in s["id"]][0]
row["pre"]["from_save"] = "pal-earned-before-andariel-2628"
def ap(n):
    p = subprocess.run(["go", "run", "./cmd/d2scenario", "door-apply", "-variants", r + "/data/doorbench/variants.json", n], input=json.dumps(row), capture_output=True, text=True, cwd=r)
    assert p.returncode == 0, p.stderr
    return json.loads(p.stdout)
k, h = ap("no-kit"), ap("half-life")
assert k["pre"]["clear_kit"] and k["pre"]["bench_stage"] and not k["pre"].get("belt") and not k["pre"].get("pack") and k["expect_label"] == "Unverified", k["pre"]
assert h["pre"]["life_pct"] == 50 and h["pre"]["bench_stage"] and not h["pre"].get("clear_kit") and h["expect_label"] == "Unverified", h["pre"]
P
# badvars2: known-bad variants that survive the town chores: 10 Sorceress jobs each; chicken-high merges the knob, no-kit-nogold stages clear_kit and clear_gold
out=$(env "$D" plan --keys sorc-earned-before-andariel-2730=Sorceress --variants chicken-high,no-kit-nogold 2>&1)
[ "$(echo "$out" | grep -c '^sorc-earned-before-andariel-2730 Sorceress chicken-high ')" = 10 ] && [ "$(echo "$out" | grep -c '^sorc-earned-before-andariel-2730 Sorceress no-kit-nogold ')" = 10 ] && ok "plan: 10 Sorceress jobs each for chicken-high and no-kit-nogold" || bad "plan badvars2: $out"
python3 -I - "$repo" <<'P' && ok "chicken-high merges combat.chickenPct 45 over trigger.knobs; no-kit-nogold stages clear_kit + clear_gold" || bad "badvars2 apply"
import json, subprocess, sys
r = sys.argv[1]
row = [s for s in json.load(open(r + "/tools/provingground/scenarios/doorbench.json"))["scenarios"] if "sorceress" in s["id"]][0]
row["pre"]["from_save"] = "sorc-earned-before-andariel-2730"
row.setdefault("trigger", {}).setdefault("knobs", {})["x.keep"] = 1
def ap(n):
    p = subprocess.run(["go", "run", "./cmd/d2scenario", "door-apply", "-variants", r + "/data/doorbench/variants.json", n], input=json.dumps(row), capture_output=True, text=True, cwd=r)
    assert p.returncode == 0, p.stderr
    return json.loads(p.stdout)
c, g = ap("chicken-high"), ap("no-kit-nogold")
assert c["trigger"]["knobs"]["combat.chickenPct"] == 45 and c["trigger"]["knobs"]["x.keep"] == 1 and not c["pre"].get("clear_kit"), c["trigger"]
assert g["pre"]["clear_kit"] and g["pre"]["clear_gold"] and g["pre"]["bench_stage"] and g["expect_label"] == "Unverified", g["pre"]
P
# sabvars: knob known-bad variants (arena K1/K2); the pk4-* twins carry the kit-hp4mp4-pk4 stage plus the knob
python3 -I - "$repo" <<'P' && ok "sabvars: slow-cast and no-pack-drink set their knobs; pk4-* twins keep the pk4 stage; Sorceress only" || bad "sabvars apply"
import json, subprocess, sys
r = sys.argv[1]
row = [s for s in json.load(open(r + "/tools/provingground/scenarios/doorbench.json"))["scenarios"] if "sorceress" in s["id"]][0]
row["pre"]["from_save"] = "sorc-earned-before-andariel-2730"
def run(n):
    return subprocess.run(["go", "run", "./cmd/d2scenario", "door-apply", "-variants", r + "/data/doorbench/variants.json", n], input=json.dumps(row), capture_output=True, text=True, cwd=r)
def ap(n):
    p = run(n)
    assert p.returncode == 0, p.stderr
    return json.loads(p.stdout)
ref = ap("kit-hp4mp4-pk4")["pre"]
a, b = ap("slow-cast"), ap("no-pack-drink")
assert a["trigger"]["knobs"]["combat.castGapMs"] == 1200 and not a["pre"].get("belt"), a["trigger"]
assert b["trigger"]["knobs"]["combat.fightRefillN"] == 0 and b["trigger"]["knobs"]["combat.packDrinkPct"] == 0, b["trigger"]
for n, key in (("pk4-slow-cast", "combat.castGapMs"), ("pk4-no-pack-drink", "combat.packDrinkPct"), ("pk4-slow-potion", "combat.potionGapMs"), ("pk4-cg3", "bot.castGuardMode"), ("pk4-cg3-leave-time", "bot.castGuardMode")):
    c = ap(n)
    assert key in c["trigger"]["knobs"] and c["pre"]["belt"] == ref["belt"] and c["pre"]["pack"] == ref["pack"] and c["expect_label"] == "Unverified", c["pre"]
assert ap("pk4-slow-potion")["trigger"]["knobs"]["combat.potionGapMs"] == 3000
assert ap("pk4-cg3")["trigger"]["knobs"]["bot.castGuardMode"] == 3 and "combat.leaveTime" not in ap("pk4-cg3")["trigger"]["knobs"]
l = ap("pk4-cg3-leave-time")["trigger"]["knobs"]
assert l["bot.castGuardMode"] == 3 and l["combat.leaveTime"] == 1, l
row["matrix"]["classes"] = ["Paladin"]
for n in ("slow-cast", "no-pack-drink", "pk4-slow-potion", "pk4-cg3", "pk4-cg3-leave-time"):
    assert run(n).returncode != 0, n
P
[ "$fails" = 0 ] && echo "doorbench_test: all ok" || { echo "doorbench_test: $fails FAILED"; exit 1; }
