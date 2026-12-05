# route.manaKitFit criteria run, Mac lab, 2026-12-04 (card dlmana2)

> status: RESULT IN, criteria NOT met (the knob is inert in the task guard). Tags: V = read from the run files on the Mac lab or in the repo, S = from code reading, U = unverified. Dark-launch row `data/darklaunch/route.manaKitFit.json`; research `docs/research/sorceress-stall-clvl16-2026-12-01.md` F3.

## 1. Question

Enable criteria of the row: `go test ./internal/task ./internal/bot` green, and a sandbox Sorceress run at 65 max mana with no `route guard: blocked monastery (N mana potions` line, no new hard invariant breach and no death on a guarded transit in a 2 h window. Two arms on the same seeds: knob `route.manaKitFit` 0 (before) and 1 (after).

## 2. Setup (V)

- Row `route.manakitfit-sorc` (`tools/provingground/scenarios/manakitfit.json`): banked Sorceress, clvl 16, 0 gold, 4 healing potions in the belt, 1 Minor Mana Potion in the pack, town start; 120 virtual minutes (about 6 to 13 wall minutes per seed on the M4 mini). Setup is CHEATED (level, items by SETUP verbs); nothing is written after the start (`no_writes` passed on every seed: writes after start 0). The result is a mechanics check of the guard, never evidence for pace or balance.
- Seeds 930 to 937, registered before any run in `data/seeds/heldout.json` under `manakitfit` (criteria track, not part of the 10-seed rule).
- Arm 1 (knob 1): job `20261204-194638-2ce43e-05740d`. Arm 0 (knob 0): job `20261204-195946-2f4a16-3815b9`. Both `tools/labmac.sh run --env D2SCEN_KNOBS=route.manaKitFit=K --ttl 7200 run -id route.manakitfit-sorc -class Sorceress -parallel 2`, the lab engine of `~/maclab/engine/ENGINE.txt`, bot tree of branch agent/dlmana. A one-seed trial of arm 0 (seed 930, job `20261204-193917-2a45bd-f5ca80`) came first.
- The knob reaches the bot: the run's `state/tuning.json` held `{"route.manaKitFit":1,...}` (V, read from the slot directory during the run).
- Max mana of this hero is 35 at clvl 16 (V, `maxMana` in the minute lines), not 65. The kit need is 1 potion at 35 and at 65 (ceil(max mana x 40 percent / 30)), so the criterion is exercised the same way.

## 3. Result

Per seed, `monblocks` = lines `route guard: blocked monastery (N mana potions` (V, grep of each bot log), deaths = `character died` lines, writes after start 0 on all 16 runs, every run RED on the guard assert (`max 0`).

| seed | knob 0 blocks | knob 0 deaths | knob 1 blocks | knob 1 deaths |
|---|---|---|---|---|
| 930 | 42 | 0 | 49 | 1 |
| 931 | 27 | 0 | 9 | 0 |
| 932 | 54 | 1 | 32 | 0 |
| 933 | 29 | 1 | 26 | 0 |
| 934 | 35 | 0 | 25 | 1 |
| 935 | 29 | 1 | 49 | 1 |
| 936 | 31 | 0 | 26 | 1 |
| 937 | 43 | 0 | 40 | 0 |
| total | 290 | 3 | 256 | 4 |

The block counts differ by seed noise (different play after the first minutes), not by the knob: both arms show the flat text `1 mana potions < 3 (caster)` in the first guard line of every seed (V). All deaths are in area 26 (Dark Stalker, Returned Mage, Dark Lancer kills). A hard invariant count was not read per run (U): the row asserts do not cover it.

## 4. Finding: the knob does not reach the task guard (S, confirmed by the arms)

Arm 1 shows the same flat floor as arm 0: `route guard: blocked monastery (1 mana potions < 3 (caster))` in every seed. With the fit active the floor would be 1 and a hero with 1 potion would pass.

Cause (S, `internal/bot/task.go` and `internal/bot/routeguard.go`): the World the task layer uses (`fillRoute`, called at task.go line 399 from the task World builder) never sets `ManaKitBarPct`, `MaxMana` or `ManaPotRestore`; only `guardWorld` does (routeguard.go lines 105 to 127), which serves the orders guard, the watch API and the readiness facts. `fillRoute` computes `w.RouteBlocked` and `w.TowerBlocked` (what `fieldReady` waits on) and writes the logged `route guard:` line, so the knob changes the facts but not the gate or the log. The offline tests (`internal/task/manakit_test.go`) build the World by hand and cannot see this.

Suggested fix (not made here, `internal/bot/routeguard.go` is not owned by this card): in `fillRoute`, set the same three fields as `guardWorld` when `Tune.Route.ManaKitFit != 0` (a shared helper), plus a bot-level test that the `fillRoute` verdict at 1 potion and 35 max mana is open with the knob on and closed with it off. Then repeat this run: expected line at knob 1: none; at knob 0: unchanged.

## 5. Criteria verdict

- `go test ./internal/task ./internal/bot` green: `go test -count=1 -p 2 ./internal/task ./internal/bot` on the worker host at nice 19: both ok (task 4.4 s, bot 261 s) (V)
- No `blocked monastery (N mana potions` line at knob 1: NOT MET (every seed, see table).
- No death on a guarded transit: 3 deaths at knob 0 and 4 at knob 1, all in area 26, same kind of killers in both arms: not caused or prevented by the knob (the knob has no effect on the gate, section 4).
- Writes after start: 0 on every seed.
- The row stays dark; the knob is not flipped and the row is not graduated (coordinator and owner).

## 6. Not known

- Whether the fit would pass or open the road once wired (U: it needs the fix above).
- One hero fixture at 35 max mana; the 65 mana figure of the research doc is from the earned run (docs/probes/sorceress-rerun3-2026-12-01.md).
