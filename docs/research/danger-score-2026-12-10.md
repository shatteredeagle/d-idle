# Danger score and its four arms: one page for the next night window (2026-12-10)

> status: current consolidation. Merges docs/probes/dangerscore-2026-12.md, docs/research/danger-score-2026-12-05.md (design), danger-score-fight-decisions-2026-12-08.md (arena result), danger-elemental-scale-2026-12-08.md, decomp-arms-2026-12-09.md and andy11-arm-2026-12-09.md. Nothing was run for this page. Tags: V = read in this worktree or in the cited doc's own V line (re-read, not re-run), S = from a doc, U = inference. Classic 1.14d only.

## 1. What was measured (the arena card, V from the result doc)
- Card dangerscore (TASK-2023): `combat.dangerScore` 1 adds `score = expected damage of the hostiles in the next 2 s / (life - chicken line)`; from 100 percent drink, else portal, else step away; from 60 percent drink early (design doc). Default 0, dark.
- Arena rows (`data/seeds`-registered seeds 2100-2107, 8 seeds per cell, 80 runs, all GREEN, writes after start 0; rows in `docs/probes/dangerscore-2026-12.rows.json`): Blood Moor, 20 Fallen and 8 Zombies beside the hero at 35 percent life, 2 healing and 6 mana potions, T10 kit, 8 virtual minutes. Paladin and Sorceress at clvl 14 and 18, arms off, on, and an off/off A/A at clvl 14.
- Result: 0 deaths in all 80 runs, kills inside A/A noise (Paladin c14 off 779 vs 848), pinned time (no attack for over 5 s) +16 s (c14) and +25 s (c18) with the score on, Sorceress bit-identical apart from log lines. Verdict: no evidence for or against; leave 0. CHEATED/IMPOSSIBLE setup, direction only. The missing row is one where the old rules die (no portal, no potions, a pack that kills a clvl 14 hero in about 10 s).
- Side findings (V): `life_pct` setup fixed to be the last write with read-back; monstats damage columns are percent of the monlvl DM row (Andariel Normal model 15.2 vs measured mean about 20); `MonsterDps`, `ShooterPeak`, `TopHit` read them as points (about 12 times too high at level 12), unchanged; the elemental term was unscaled (fixed behind `danger.Params.ElemDMPct`, default off, card dangerelem).
- Local lab data of the arena run (S, not in the repo): the local lab dir `dangerscore/` (`res/<class>-c14|c18-off|on`, `agg.py`, `batch.sh`, `one.sh`, engine 2026-12-04 fork build). `batch.sh CLASS` ran `D2SCEN_KNOBS=combat.dangerScore=0|1 tools/provingground/run.sh -id danger.crowd.<class>.c14|c18 -class C -repeat 1 -parallel 1 -out DIR` at nice 19.

## 2. The four arms (all merged to main, all default 0, nothing run)
All rows live in `tools/provingground/scenarios/levelfresh.json` (V: ids, seeds and budget read there), tier nightly, budget `virtual_min` 4000, `wall_min` 600, `stop_on boss_killed`. Every row is a fresh earned hero (zero setup writes, so NOT cheated; the only arms in this family that can count as evidence). Seeds are registered in `data/seeds/heldout.d/{decomparms,andy11}.json`.

| Arm | Knob (default 0) | Rows and seeds | Control | Is it play-changing today? |
|---|---|---|---|---|
| `-packdanger` | `combat.packDangerNormal` 1: Normal affix ratings Lightning Enchanted 0 to 2, Cold Enchanted 0 to 1, Cursed 0 to 1, Aura Enchanted 2 to 1 (Fire Enchanted stays 1); Nightmare and Hell untouched. Feeds the poverty pack skip and the unique-fight ladder | `level.fresh-andariel-b-packdanger` Paladin 4700-4703; `...-sorc-b-packdanger` Sorceress 4704-4707 | existing `level.fresh-andariel-b` (2600-2605) and `-sorc-b` (2710-2713), same build and setup, different seeds | yes (no score needed) |
| `-dangerflat` | `combat.dangerScore` 1 only (flat 1500 ms attack interval); control of the next arm | `level.fresh-andariel-b-dangerflat` Paladin 4710-4713; `...-sorc-b-dangerflat` Sorceress 4714-4717 | itself is the control | yes, because the score is on |
| `-hitclass` | `combat.dangerScore` 1 plus `combat.dangerHitClass` 1: per-family attack interval from `internal/combat/dangerhit.json` (Fallen 1000, Shaman 1280, Zombie 1240, Brute 1080, Crow 1040, Rogue 1240, Skeleton 1360, Wraith 1320, Arach 1080 ms); Fallen packs score 1.5 times higher | `level.fresh-andariel-b-hitclass` 4710-4713; `...-sorc-b-hitclass` 4714-4717 (same seeds as dangerflat, paired) | `-dangerflat` | only with the score on; alone it has no effect |
| `-andy11` | `quests.andarielGateLevel` 11: the Andariel act gate row (18 today) drops to clvl 11, boss kit shopping starts at 9. Floors NOT lowered: 6 healing potions, body armour, boss kit gate, Underground Passage floor, ROUTEGUARD (merc or clvl 20 plus kit) | `level.fresh-andariel-b-andy11` Paladin 3900-3903; `...-sorc-b-andy11` Sorceress 3904-3907 | `-b` / `-sorc-b` with the same knobs; to pair by seed rerun them with `-seed 3900..` | yes (user decision 2026-12-09) |

Both rows of a pair set the same knobs through the row (`knobs` block) except the one under test; check with `d2scenario` effective-config (`docs/process/effective-config.md`) before the night.

## 3. How to run each (exact commands)
Template from the fork-flip re-baseline (V: `docs/probes/fork-flip-2026-12-09.md`, same row family). Run from a worktree of main on the worker host, never on the head box. `LABFORK`, `LABDATA`, `LABHERO` are the lab env roles from `tools/env.sh`; use the engine link `d2d.current` unless a card pins another (U: confirm `release/fork-pins.json` that night).

```
cd ~/code/d2lod-bot   # a clean worktree of main on the worker host
run() {  # run ROW CLASS [SEED]   one runner invocation = one "run" below
  row=$1; cls=$2; W=$LABWORK/dangernight/$row; mkdir -p $W/out
  PG_DIR=$W/pg PG_D2D_BIN=$LABFORK/bin/d2d.current PG_DATA=$LABDATA PG_HERO_CORPUS=$LABHERO \
  D2D_AGENT=dangernight PG_JOB=dn-$row \
    tools/agentrun.sh dangernight --ttl 25200 -- nice -n 19 \
    tools/provingground/run.sh -id $row -class $cls ${3:+-seed $3} -parallel 2 -out $W/out
}
run level.fresh-andariel-b-andy11        Paladin
run level.fresh-andariel-sorc-b-andy11   Sorceress
run level.fresh-andariel-b-packdanger    Paladin
run level.fresh-andariel-sorc-b-packdanger Sorceress
run level.fresh-andariel-b-dangerflat    Paladin
run level.fresh-andariel-b-hitclass      Paladin
run level.fresh-andariel-sorc-b-dangerflat Sorceress
run level.fresh-andariel-sorc-b-hitclass Sorceress
# seed-paired controls for andy11 (without -seed the row runs its own matrix, i.e. 2600-2605):
for s in 3900 3901 3902 3903; do run level.fresh-andariel-b Paladin $s; done
```
Without `-seed` a row runs every seed of its matrix. `-parallel 2` is a proposal (U: one core per instance, `tools/capacity.sh --add 2` first). One row at a time; all rows must be started inside the window and killed by 07:00 (`tools/agentreap.sh dangernight`). Judge each run from `results.json`: `boss_killed`, status, `writes after start: 0`, engine line; deaths, chickens, poverty skips and `danger score` lines from the bot log (`danger score` is logged only when the score is known; the arena `agg.py` greps them).

Offline proof that the knobs are inert at 0: `go test -count=1 ./internal/combat -run 'TestDangerHitClassKnob|TestPackDangerNormalKnob'` (docs/research/decomp-arms-2026-12-09.md section 4).

## 4. Expected cost
- Row cap 600 wall minutes per seed, `stop_on boss_killed` (V). Typical wall time per seed to Andariel: not measured in any doc I found, so U. The nearest anchor: the fresh clvl 18 leveling run was cut at clvl 17 after 1296 game minutes by a 7200 s ttl (levelfresh.sh header, S), so a fresh hero to Andariel is many wall hours; a 600 min cap means one seed can eat 10 hours, longer than the whole window (8 hours).
- Consequence (U): with `-parallel 2` one 4-seed row is at best 2 cap-lengths, so the realistic yield is one to two rows per night, not eight. "Max 3 runs" cannot cover the 10 rows above. The decomparms doc estimates each row at "about the cost of one chickenprior row" (S); chickenprior actuals were not found in the repo.
- Mitigation to decide first: run 2 seeds per row (add `-seed` runs) or lower `wall_min` for a night pass; both change the evidence, so the coordinator decides. Reads from fewer than 4 seeds are direction only (andy11 doc: difference under about 2 seeds is noise, U).

## 5. Proposed order (3 runs per night window, 23:00 to 07:00 EST)
Ranked by value, not by cheapness. dangerScore is dark by user decision 2026-12-08, so its two arms come last; `-hitclass` says nothing about enabling the score.
1. Night 1: `-andy11` Paladin (3900-3903), then `-packdanger` Paladin (4700-4703), then the seed-paired `-b` control on 3900-3903 (4 single-seed runs of one row are still one "row" of cost, count them as one run only if the coordinator agrees; else control with the existing 2600-2605 nightly history, unpaired, U). andy11 may stall before Andariel on the road floors (1412 refusals in an earlier sorc-b run, andy11 doc); read the refusal reason, do not count a stall as a kill-rate loss without it.
2. Night 2: `-andy11` Sorceress, `-packdanger` Sorceress, plus the second control as above.
3. Night 3: `-dangerflat` and `-hitclass` Paladin, then Sorceress on the next night. Only if the owner wants the score revisited; the arena card showed no death-prevention signal, so a "kills a clvl 14 hero in 10 s" arena row (no portal, no potions) is the cheaper, more informative next experiment than these two rows. It would be CHEATED/IMPOSSIBLE (direction only).

## 6. Open questions
- Is a "run" one seed, one row-class, or one invocation? Changes the plan above by a factor of 4.
- Pair controls by seed (extra runs) or accept unpaired `-b` history?
- Wall cap 600 vs an 8 hour window: lower it for the night, or accept censored seeds?
- Engine pin for the night (`d2d.current`, e1c33aac0 line per fork-flip doc, U whether still current).
