# Night plan, worker-host window 2026-12-10 23:00 to 07:00 EST (docs only, nothing started)

> status: window and slot count superseded by `docs/probes/night-plan-v2-2026-12-10.md` (00:00 to 08:30 EST, up to 8 concurrent, owner decision 2026-12-10); the row catalogue and commands below still apply.

Author: agent nightplan. Tags: V = read today in the cited file or ledger, S = secondary, U = unverified or estimate. Rules applied: at most 3 concurrent runs, hidden instances only, `tools/capacity.sh --add 1` before each start (a verdict of NO means wait, never override), gates only from clean Earned (or declared-kit Verified) runs (docs/process/run-labels.md), one run = one `tools/provingground/run.sh` invocation with `-parallel 1`, everything under `tools/agentrun.sh nightplan --ttl 28000` so `tools/agentreap.sh nightplan` empties the list at 07:00.

## 0. Facts the plan rests on
- Shipped pin: `didle-line-20261209`, commit `e882f88bd` (V release/fork-pins.json). The lab link `d2d.current` is the build of `e1c33aac0` (V `ls $LABFORK/bin`: only `d2d.rebase-20261208-e1c33aac-linuxbuild`; no `e882f88bd` build there). The 11 commits between them change no game-rule file (V docs/probes/fork-flip-2026-12-09.md, S for the claim itself). DECISION NEEDED before 23:00: either accept `d2d.current` as "the shipped line" and say "engine e1c33aac0" in every result, or build `e882f88bd` into `$LABFORK/bin` first. The plan assumes the first (U).
- Wall time per run on worker host (V `~/.cache/earnedrun/sum/*/ledger.jsonl`, `wall_s`, load 15 to 22, `-parallel 1`): Paladin to Andariel 64 to 96 min wall for 410 to 456 game min (pace about 5 to 6.6x); Sorceress 318 to 490 min wall for 1860 to 3010 game min. A Sorceress seed also VOIDed at the 600 min wall cap (2828) and four others at the 240 min ttl. Estimates below use 80 min per Paladin run and 8 h per Sorceress run (U for tonight's load).
- Seed register: 2740, 2741, 2780, 2781 (earned15), 2828 (chickenprior), 3900 to 3903 (andy11), 4700 (decomparms), 13000 (denarm) are registered; the register is by seed, not by row, so any row may run any registered seed (V grep of data/seeds/heldout.d). The three `rb-` controls 6001 to 6003 are unregistered, hence Unverified (V RUN.txt), and are NOT reused.
- Window capacity: 3 slots x 8 h = 24 slot-hours. Demand below is about 33 h, so the cut line is explicit in section 3.

## 1. Slot A: triage first, then the danger arm (about 8 h)
Why first: the red families block a green nightly and the board family is cheap (minutes, U: step rows, budget in the row). Then the one danger arm the owner already decided (andy11, user decision 2026-12-09).

| order | run | command row id, class, seed | wall (est) | answers |
|---|---|---|---|---|
| A1 | board red triage | `board.sm.stop-idempotent` Paladin 11, then Sorceress 11 | 10 to 20 min (U) | green at `-parallel 1` = load flake (the API triggers are wall seconds, V pg-nightly-red doc); red = quest-board regression of 12-06..09 |
| A2 | Act 2 hand-in | `drill.act2.duriel.stepexec` Paladin 11 (x3) | 3 x under 3 min (U) | Tyrael and Jerhyn hand-in after the tyrael fix (record 14 reaches 0x0021) |
| A3 | Summoner word | `drill.act2.summoner.stepexec` Paladin and Sorceress, seeds 3, 7, 11 | 6 x under 3 min (U) | summjournal: records 12 and 13 set (0x2001), `writes after start: 0` |
| A4 | other red families | one run each: `combat.*` (one of pets, traps, teleport), `drill.act2.cube.stepexec` Sorceress 3, `drill.act2.assemble.stepexec` Sorceress 3 | 30 min total (U) | whether the families are product or budget |
| A5 | danger | `level.fresh-andariel-b-andy11` Paladin seeds 3900, 3901, 3902, 3903 in turn | 4 x 80 min = 5.3 h (U) | does lowering the Andariel gate to clvl 11 kill faster without more deaths (unpaired control: existing `-b` history 2600 to 2605, direction only, U) |

Commands (shape from docs/research/danger-score-2026-12-10.md section 3; `LABFORK`, `LABDATA`, `LABHERO`, `LABWORK` come from `tools/env.sh`):
```
cd <clean worktree of origin/main on the worker host>
run() { # run ROW CLASS SEED
  W=$LABWORK/night/$1-$3; mkdir -p $W/out
  tools/capacity.sh --add 1 || return          # stop on NO
  PG_DIR=$W/pg PG_D2D_BIN=$LABFORK/bin/d2d.current PG_DATA=$LABDATA PG_HERO_CORPUS=$LABHERO \
  D2D_AGENT=nightplan D2SCEN_SNAP_ROOT=$W/snaps PG_JOB=np-$1-$3 \
    tools/agentrun.sh nightplan --ttl 28000 -- nice -n 19 \
    tools/provingground/run.sh -id $1 -class $2 -seed $3 -parallel 1 -out $W/out
}
run board.sm.stop-idempotent Paladin 11
run board.sm.stop-idempotent Sorceress 11
for s in 11 11 11; do run drill.act2.duriel.stepexec Paladin $s; done   # same seed x3: use distinct -out dirs
for s in 3 7 11; do run drill.act2.summoner.stepexec Paladin $s; run drill.act2.summoner.stepexec Sorceress $s; done
for s in 3900 3901 3902 3903; do run level.fresh-andariel-b-andy11 Paladin $s; done
```
Act 2 drills: docs/probes/act2-offline-results-2026-12-10.md section "Live-only steps" lists them as `tools/live.sh act2live d2scenario run -id ROW -seed N`; either entry point is fine if the flags are unchanged (U), but a drill started by `live.sh` owns an instance and counts as one of the 3 runs, so run it only inside slot A, never beside three PG runs. The drill rows with a CHEATED start are mechanics only (never evidence about balance).

## 2. Slot B: the paired shipped-engine batch (about 8 h), the flip evidence
Source: docs/research/phase2-results-2026-12-10.md section 5, flips 1 and 3 (Paladin `route.roadFloorsOff`, Paladin `town.beltTrigger`), step 6 ("control and treatment on the shipped engine, same host, same seeds"). All three arms use the SAME seeds so they pair by seed: control row `level.fresh-andariel-b`, treatments `level.fresh-andariel-b-nofloor` and `level.fresh-andariel-b-potion` (V row ids and knobs in levelfresh.json; the treatment seed lists 2740 to 2745 and 2780 to 2785 are only defaults, `-seed` overrides).

Order (interleaved so a cut at 07:00 still leaves complete pairs): seed 2740: control, nofloor, potion; seed 2741: control, nofloor, potion. Six runs, about 80 min each = 8 h (U), the last pair may be cut; two seeds per arm is direction only (the phase2 doc's n was 4).
```
for s in 2740 2741; do
  run level.fresh-andariel-b          Paladin $s
  run level.fresh-andariel-b-nofloor  Paladin $s
  run level.fresh-andariel-b-potion   Paladin $s
done
```
Answers: whether the old-engine finding (nofloor median 404 vs 456 min, 0 deaths; potion 430, 0 deaths, V phase2 doc table) holds on the shipped line. Read from `results.json` `boss_killed`, deaths and minutes in the last `minute` bot-log line, engine line, `writes after start: 0`. Label should print Earned; anything else is Unverified, do not count it (reason is printed by the runner).

## 3. Slot C: Sorceress chicken seed 2828 rerun (the whole window)
`run level.fresh-andariel-sorc-b-chicken Sorceress 2828`, ttl 28000 s (7.8 h). Answers the open item "rerun 2828" (VOID at the 600 min wall cap, V phase2 doc section 2; 2829 RED with `potion-not-drunk`, so the Sorceress chicken verdict hangs on it). Risk: completed Sorceress chicken runs took 466 and 488 min wall (V ledger) against an 480 min window, so about half the chance it is censored again (U). Mitigation: start at 23:00 sharp, give it the least loaded slot, and if the window cannot hold it the result is VOID again, not a loss. Alternative if you prefer certainty: drop it and put `level.fresh-andariel-b-packdanger` Paladin 4700 to 4703 here (4 x 80 min); the chicken arm is a "keep control values" proposal either way, so this slot has the lowest decision value of the three (U).

## 4. What each slot is ranked by
1. Slot A first half: cheapest, and unblocks the nightly (the triage tells whether board.* is flake or regression).
2. Slot B: the only evidence that can justify two default flips; needs the shipped engine, so it cannot be answered from old data.
3. Slot A second half (andy11): already owner-approved, one row.
4. Slot C: Sorceress chicken, resolves one VOID, lowest odds of finishing.

## 5. Skip tonight, and why
- Den of Evil arms (`level.fresh-andariel-b-denarm-{ours,sl,sp}` seeds 13000 to 13003, and the sorc rows 13004 to 13007; V levelfresh.json notes): 24 full runs, no slot left; night 2 or 3, Paladin first. The `-sp` arm is only the clvl 8 half (gold not expressible, V row notes).
- `-packdanger` (night 2 per docs/research/danger-score-2026-12-10.md section 5), `-dangerflat`, `-hitclass`, the Sorceress andy11 and packdanger rows: night 2 and 3; the arena card showed no death-prevention signal, so the cheaper CHEATED arena row is the better first experiment for the last two (V doc section 5).
- Act 2 earned rows (`level.fresh-act2*`, `-sorc*`, rows 4 to 6 of the act2off live table): each is many hours (clvl 17 alone is 1,700 to 2,500 game minutes for the Sorceress); `level.fresh-act2` Paladin 2800 is the first to schedule on a free night, ahead of the Sorceress rows.
- `necro.drill.act2.*`: CHEATED start, mechanics only; no slot value tonight.
- `cain.scroll.sandbox` red: BLOCKED by missing `D2D_BIN_SANDBOX` in the nightly (V pg-nightly-red doc), infrastructure not a run.
- Same-seed re-pairs of old-engine Sorceress arms: the old-engine Sorceress evidence is confounded with host load; do not spend 8 h per run on Sorceress treatments until a Paladin pair on the shipped engine holds.
- Everything that is `-parallel 2`: one core per instance, 3 slots cover it.

## 6. Before 23:00 and after 07:00
- Before: clean worktree on a commit on origin/main (Earned needs it), `labrun <worker host> -- top -bn2 -d1` (idle plus nice at least 25 percent), the engine decision from section 0, confirm effective config for the three Slot B rows (`docs/process/effective-config.md`; the only knob differences must be roadFloorsOff plus the four Forgotten Tower knobs, and beltTrigger).
- At 07:00: `tools/agentreap.sh nightplan` then `tools/agentreap.sh --list` (must be empty), `tools/game.sh stop` for any instance of yours, summarize with `~/.cache/earnedrun/summarize.sh` or the ledger `d2scenario ledger`, tag each result with label, engine commit, seed, `writes after start`.
