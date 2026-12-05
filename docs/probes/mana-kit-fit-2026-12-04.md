# route.manaKitFit criteria run, Mac lab, 2026-12-04 (card dlmana2)

> status: RESULT IN after the wiring fix (section 4): the flat floor is gone with the knob on, but the criteria are NOT met as written (50 `0 mana potions < 1` lines remain, 4 deaths at the Monastery Gate vs 3 with the knob off). Tags: V = read from the run files on the Mac lab or in the repo, S = from code reading, U = unverified. Dark-launch row `data/darklaunch/route.manaKitFit.json`; research `docs/research/sorceress-stall-clvl16-2026-12-01.md` F3.

## 1. Question

Enable criteria of the row: `go test ./internal/task ./internal/bot` green, and a sandbox Sorceress run at 65 max mana with no `route guard: blocked monastery (N mana potions` line, no new hard invariant breach and no death on a guarded transit in a 2 h window. Two arms on the same seeds: knob `route.manaKitFit` 0 (before) and 1 (after).

## 2. Setup (V)

- Row `route.manakitfit-sorc` (`tools/provingground/scenarios/manakitfit.json`): banked Sorceress, clvl 16, 0 gold, 4 healing potions in the belt, 1 Minor Mana Potion in the pack, town start; 120 virtual minutes (about 6 to 13 wall minutes per seed on the M4 mini). Setup is CHEATED (level, items by SETUP verbs); nothing is written after the start (`no_writes` passed on every seed: writes after start 0). The result is a mechanics check of the guard, never evidence for pace or balance.
- Seeds 930 to 937, registered before any run in `data/seeds/heldout.json` under `manakitfit` (criteria track, not part of the 10-seed rule).
- Arm 1 (knob 1): job `20261204-194638-2ce43e-05740d`. Arm 0 (knob 0): job `20261204-195946-2f4a16-3815b9`. Both `tools/labmac.sh run --env D2SCEN_KNOBS=route.manaKitFit=K --ttl 7200 run -id route.manakitfit-sorc -class Sorceress -parallel 2`, the lab engine of `~/maclab/engine/ENGINE.txt`, bot tree of branch agent/dlmana. A one-seed trial of arm 0 (seed 930, job `20261204-193917-2a45bd-f5ca80`) came first.
- The knob reaches the bot in both pairs: the run's `state/tuning.json` held `{"route.manaKitFit":1,...}` (V, read from the slot directory during the run).
- Max mana of this hero is 35 at clvl 16 (V, `maxMana` in the minute lines), not 65. The kit need is 1 potion at 35 and at 65 (ceil(max mana x 40 percent / 30)), so the criterion is exercised the same way.

## 3. Result, first pair (before the fix)

Knob 1 and knob 0 both showed `1 mana potions < 3 (caster)` on every seed (arm 1: 256 block lines, 4 deaths; arm 0: 290, 3 deaths): the knob was inert in the task guard (section 4).

## 4. Finding and fix

Cause (S, then confirmed by the second pair): the World the task layer uses (`fillRoute`, called from task.go) never set `ManaKitBarPct`, `MaxMana` or `ManaPotRestore`; only `guardWorld` did. `fillRoute` computes `RouteBlocked` and `TowerBlocked` (what `fieldReady` waits on) and writes the logged `route guard:` line, so the knob changed the facts but not the gate or the log.

Fix (`internal/bot/routeguard.go`): one helper `fillManaKit(w, p)` sets the three fields when `route.manaKitFit` is on; `guardWorld` and `fillRoute` both call it. Test `internal/bot/manakitfit_test.go` (`TestFillRouteManaKitFit`): Sorceress at 35 and 65 max mana with 1 potion is open at knob 1 and closed at knob 0 (flat floor 2); with 0 potions it stays closed; Necromancer (caster, no percent) and Paladin are identical at knob 0 and 1. It FAILED first with the helper call removed (`1 mana potions < 2 (caster), want open` at 35 and 65), passes with it. `go test -count=1 -p 1 ./internal/task ./internal/bot ./internal/env ./internal/gclock` at nice 19: all ok (V).

## 5. Result, second pair (after the fix, 8 seeds, 120 virtual minutes, writes after start 0 on all 16 runs)

Hero: banked Sorceress clvl 16, max mana 35 (V, `maxMana` in the minute lines), 4 healing potions in the belt, 1 Minor Mana Potion; potions and armor read back from the minute lines of the bot log only (`beltBoxes`, `packMP`; `armor` reads `?`), so a live equipment readback was NOT captured (U).

`blocks` = `route guard: blocked monastery (N mana potions` lines; the second number is the floor named in the line. Invariants are the `invariant` WARN lines of the bot log, counted by name.

| seed | knob 0 blocks (floor) | knob 0 deaths | knob 1 blocks (floor) | knob 1 deaths | invariants knob 0 | invariants knob 1 |
|---|---|---|---|---|---|---|
| 930 | 42 (3) | 0 | 12 (1) | 1 | no-kit 11, stuck-in-pack 1 | no-kit 11 |
| 931 | 27 (3) | 0 | 1 (1) | 0 | no-kit 9, fight-stall 1 | no-kit 13, fight-stall 1 |
| 932 | 54 (3) | 1 | 5 (1) | 0 | no-kit 18, fight-stall 1, town-thrash 2 | no-kit 25, fight-stall 2, town-thrash 5 |
| 933 | 29 (3) | 1 | 3 (1) | 0 | no-kit 14 | no-kit 17, town-thrash 1, fight-stall 1 |
| 934 | 35 (3) | 0 | 3 (1) | 1 | no-kit 20 | no-kit 22, no-earn 1 |
| 935 | 29 (3) | 1 | 11 (1) | 1 | no-kit 14, fight-stall 1 | no-kit 8 |
| 936 | 31 (3) | 0 | 5 (1) | 1 | no-kit 22, stuck-in-pack 1, town-thrash 6 | no-kit 19, town-thrash 2 |
| 937 | 43 (3) | 0 | 10 (1) | 0 | no-kit 10 | no-kit 11 |
| total | 290 | 3 | 50 | 4 | no-kit 118 | no-kit 126 |

(`no-kit` = `field-entry-no-kit`.) Knob 0 repeats the first pair's knob 0 arm line for line on every seed, so the runs are deterministic and the pairs are comparable (V). All 7 deaths are in area 26 (the Monastery Gate, V: area 27 is the Outer Cloister in the barracks row).

## 6. Verdict against the enable criteria

- Tests green: MET.
- No `blocked monastery (N mana potions` line at knob 1: NOT MET as written (50 lines). What changed: every line at knob 0 names the flat floor 3 (290 lines, with 1 or 2 potions in hand); every line at knob 1 reads `0 mana potions < 1`, the hero had used its single potion and the road closes until it buys one (the hero has 0 gold in this fixture). The fit works as designed: a hero holding 1 potion passes at 35 max mana.
- No new hard invariant breach: kinds at knob 1 that knob 0 does not show: `no-earn` (1, seed 934); kinds at knob 0 that knob 1 does not show: `stuck-in-pack` (2). `field-entry-no-kit` (118 vs 126) and `town-thrash`, `fight-stall` appear in both. Whether `no-earn` is new or noise is U (one line, one seed).
- No death on a guarded transit: NOT MET in either arm (3 at knob 0, 4 at knob 1, all at the Monastery Gate). The knob did not add deaths beyond what the same road already costs a clvl 16 hero with a thin kit; 4 vs 3 on 8 seeds is not a measurable difference (U).
- The row stays dark and the knob is not flipped. Graduate or retire is the owner's call; this run does not show the fit helping survival, only that it opens the road to a hero with one potion.

## 7. Not known

- Whether a survival gain exists at all: deaths at the gate are the same order in both arms (U, 8 seeds).
- Max mana 65 was not run (fixture hero reads 35; the need is 1 potion at both).
- Live equipment readback (see section 5).
