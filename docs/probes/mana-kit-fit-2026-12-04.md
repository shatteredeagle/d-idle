# route.manaKitFit criteria run, Mac lab, 2026-12-04 (card dlmana2)

> status: RESULT IN, criteria NOT met. Tags: V = read from the run files on the Mac lab or in the repo, S = from code reading, U = unverified. Dark-launch row `data/darklaunch/route.manaKitFit.json`; research `docs/research/sorceress-stall-clvl16-2026-12-01.md` F3.

## 1. Question

Enable criteria of the row: `go test ./internal/task ./internal/bot` green, and a sandbox Sorceress run at 65 max mana with no `route guard: blocked monastery (N mana potions` line, no new hard invariant breach and no death on a guarded transit in a 2 h window. Two arms on the same seeds: knob `route.manaKitFit` 0 (before) and 1 (after).

## 2. Setup (V)

- Row `route.manakitfit-sorc` (`tools/provingground/scenarios/manakitfit.json`): banked Sorceress, clvl 16, 0 gold, 4 healing potions in the belt, 1 Minor Mana Potion in the pack, town start; 120 virtual minutes (about 6 to 13 wall minutes per seed on the M4 mini). Setup is CHEATED (level, items by SETUP verbs); nothing is written after the start (`no_writes` passed on every seed: writes after start 0). The result is a mechanics check of the guard, never evidence for pace or balance.
- Seeds 930 to 937, registered before any run in `data/seeds/heldout.json` under `manakitfit` (criteria track, not part of the 10-seed rule).
- Arm 1 (knob 1): job `20261204-194638-2ce43e-05740d`. Arm 0 (knob 0): job `ARM0JOB`. Both `tools/labmac.sh run --env D2SCEN_KNOBS=route.manaKitFit=K --ttl 7200 run -id route.manakitfit-sorc -class Sorceress -parallel 2`, the lab engine of `~/maclab/engine/ENGINE.txt`, bot tree of branch agent/dlmana. A one-seed trial of arm 0 (seed 930, job `20261204-193917-2a45bd-f5ca80`) came first.
- The knob reaches the bot: the run's `state/tuning.json` held `{"route.manaKitFit":1,...}` (V, read from the slot directory during the run).
- Max mana of this hero is 35 at clvl 16 (V, `maxMana` in the minute lines), not 65. The kit need is 1 potion at 35 and at 65 (ceil(max mana x 40 percent / 30)), so the criterion is exercised the same way.

## 3. Result

ARMTABLE

## 4. Finding: the knob does not reach the task guard (S, confirmed by the arms)

Arm 1 shows the same flat floor as arm 0: `route guard: blocked monastery (1 mana potions < 3 (caster))` in every seed. With the fit active the floor would be 1 and a hero with 1 potion would pass.

Cause (S, `internal/bot/task.go` and `internal/bot/routeguard.go`): the World the task layer uses (`fillRoute`, called at task.go line 399 from the task World builder) never sets `ManaKitBarPct`, `MaxMana` or `ManaPotRestore`; only `guardWorld` does (routeguard.go lines 105 to 127), which serves the orders guard, the watch API and the readiness facts. `fillRoute` computes `w.RouteBlocked` and `w.TowerBlocked` (what `fieldReady` waits on) and writes the logged `route guard:` line, so the knob changes the facts but not the gate or the log. The offline tests (`internal/task/manakit_test.go`) build the World by hand and cannot see this.

Suggested fix (not made here, `internal/bot/routeguard.go` is not owned by this card): in `fillRoute`, set the same three fields as `guardWorld` when `Tune.Route.ManaKitFit != 0` (a shared helper), plus a bot-level test that the `fillRoute` verdict at 1 potion and 35 max mana is open with the knob on and closed with it off. Then repeat this run: expected line at knob 1: none; at knob 0: unchanged.

## 5. Criteria verdict

- `go test ./internal/task ./internal/bot` green: GREENNOTE
- No `blocked monastery (N mana potions` line at knob 1: NOT MET (every seed, see table).
- No death on a guarded transit: the five deaths are in area 26 in both arms' range and the same count with the knob off; not caused or prevented by the knob.
- Writes after start: 0 on every seed.
- The row stays dark; the knob is not flipped and the row is not graduated (coordinator and owner).

## 6. Not known

- Whether the fit would pass or open the road once wired (U: it needs the fix above).
- One hero fixture at 35 max mana; the 65 mana figure of the research doc is from the earned run (docs/probes/sorceress-rerun3-2026-12-01.md).
