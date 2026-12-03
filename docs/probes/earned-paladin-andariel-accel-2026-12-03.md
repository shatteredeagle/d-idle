# Earned Paladin to Andariel, accelerated lockstep, seed 13, 2026-12-03 (card earnedandy)

> status: current, ONE seed, run stopped by me at game minute 1127 of 3000 (about 72 min wall) because the hero had plateaued with the Andariel gate failing for a data-visible reason (section 4). Tags: V = read this run from the bot log, board snapshots and cheats file (`<lab dir>/earnedandy/out-loadout.earnedandy-fresh` on the worker host), S = derived, U = not shown. Follows [andariel-earned-retreat-2026-12-03.md](andariel-earned-retreat-2026-12-03.md).

## 1. Setup (V)
- Acceleration: the Proving Ground lockstep d2d (one tick = 40 ms game time, docs/d2d-tick-rate.md); no extra knob. Measured 1127 game minutes in 72 min wall = about 15.6x (early minutes slower, about 4x; later 13 to 20x) at load 6 to 8, nice 19.
- Row `loadout.earnedandy-fresh` = `loadout.paladin-andariel-board` (fresh Paladin, `quests.board` 1, board-taps for `den_of_evil,sisters_burial_grounds,act1_done` only, no boss tap, `boss.retreat` at its data default, on for the Paladin) with seed 13 and wall cap 240 min. Run from a scratch scenario dir (copy of tools/provingground/scenarios plus the row; the repo rows are unchanged). Command: `tools/provingground/run.sh -dir <scratch> -id loadout.earnedandy-fresh -class Paladin -seed 13 -parallel 1` through `tools/agentrun.sh earnedandy`, d2d `rebase-20261130-d7e6d776`, bot at origin/main 6684df15a (has #2041 and #2043).
- Label EARNED: no gear, no setup verb. `writes after start: 0` (the cheats file holds only the `runstart` marker, V). Not a gear-tier run, so not SETUP-EQUIPPED.
- Character: runner-named `Pgloadoutep13` (registered in docs/probes/test-characters.md).

## 2. Splits (baseline, first table of its kind)
Derived, not emitted: the bot has no split emitter. Method: a split is the first board snapshot (`*.board.jsonl`, written when a chunk state changes, plus a low-rate heartbeat) in which every chunk of the quest is `done`; its timestamp is matched to the nearest per-game-minute `minute` log line (one line per 1500 ticks = one game minute), and clvl, `killsGame` (the game's own kill count for the character, total), deaths, `potionsUsed`, gold and `restarts` are read from that line. Deltas are against the previous split. Error: the snapshot can lag the real completion by some game minutes (Den of Evil: a poll saw it at minute 59, the snapshot match gives 39; the table uses the snapshot match, so read split times as +-20 min). Game time is the minute-line count, never wall clock.

| split | game min | delta | clvl | kills total | kills since prev | deaths since prev | potions used (total) | gold | restarts (total) | label |
|---|---|---|---|---|---|---|---|---|---|---|
| Den of Evil | 39 | 39 | 5 | 404 | 404 | 0 | 17 | 550 | 0 | EARNED |
| Blood Raven | 185 | 146 | 11 | 1933 | 1529 | 1 | 118 | 921 | 3 | EARNED |
| Cain rescued | not reached (chunk `scroll` stayed `ready`; the bot never started it in 1127 min) | | | | | | | | | |
| Smith (Tools of the Trade) | not reached (`malus` `ready`) | | | | | | | | | |
| Countess | skipped (`ready`, never started) | | | | | | | | | |
| Andariel | not attempted (`available`, never started) | | | | | | | | | |

Hard to derive: no per-quest done event in the bot log, only board snapshots; kills "since" are differences of one cumulative counter; "restarts" is the d2d's restart counter, not boss parks. Snapshots of the save at each split were copied by hand while the run was live (the d2d rewrites its save about every minute, so the copy can lag the split by that): `<lab dir>/earnedandy/snap/den_of_evil` (taken at game minute about 59, late) and `.../sisters_burial_grounds` (about 185), files `Pgloadoutep13.{d2s,key,ma0,map}`; label EARNED. The cold dir of tools/env.sh is not mounted on this host, so nothing is in it (the splits tooling should copy them).

## 3. Per-act segments (V)
Act 1 only (area trail max 35, Tower Cellar, never Act 2). Game minute: clvl / deaths total / potions used / gold: 60: 6 / 0 / 37 / 480; 186: 11 / 1 / 118 / 921; 301: 13 / 1 / 159 / 2750; 501: 17 / 1 / 401 / 2780; 701: 19 / 1 / 591 / 3332; 901: 20 / 1 / 775 / 3602; 1127: 20 / 1 / 931 / 3231. One death (before minute 186), 16 d2d restarts. Entry minute 0, no exit.

## 4. Findings
- Blood Raven fix works: the board parked it once ("Still waiting after 60 minutes ... clvl 10 < 11", `hold_timeout`, hold `too_weak`), the pause policy lifted the park about 2 min of wall later (`autoResumes` 1) and she died; the Rogue merc then appeared (V: `merc: seen class=271 ... level=13`, revived at 1260 gold, later "revive cap"). Compare the previous run: parked for good, no merc.
- Andariel never started although the hero was clvl 20 at minute 900, 5 levels over the gate (Paladin 15 / 14 with merc, 6 potions, `torso` true, internal/plandata/actgates.json). Belt held 7 potions and a merc was alive. The `worn at zone entry` line is the same set for the whole run: `4:.. 5:.. 8:..` = weapon, shield, belt only (839 of 980 lines). The torso (and head, gloves, boots) slot stayed EMPTY. U for the exact internal reason (the board logs no held-back reason after the first one, 14:35 wall), but the `torso: true` gate is the only readiness item that cannot hold: with gear shopping/equip decisions off (`gear.decisions=player`) the earned bot never wears body armour. This is why the earned row can never reach Andariel by itself, and it is the case the fixed SETUP-EQUIPPED tier is meant to cover.
- Needed fix A (bot/board data): either the readiness `torso` item must be satisfiable by an earned path (bot equips a found/bought body armour), or the earned row needs the tier. Needed fix B: log the held-back reason of the Andariel chunk when the gate state changes (clvl, torso, potions, merc); it printed nothing for 1000 game minutes.
- `boss.retreat` was never exercised (no Andariel attempt).

## 5. Staged gear run: BLOCKED (V)
Rows `loadout.earnedandy-t18-stage` and `-t10-stage`: `pre.from_save pal-canary-clvl20` (played clone, EARNED) plus `pre.gear_tier` `Paladin/T18` and `Paladin/T10`. Both BLOCKED at seeding, 0 s: `debug give mbt pack: d2d: no room` (T18) and `debug give vbt pack: d2d: no room` (T10). The clone's pack is full and the tier code gives each item into the pack before wearing it. The doc rule (docs/cheats.md, staged runs: "unequip, clearinv, give, equip") is not implemented: `BuildSetup`/the worn seed emits no `debug clearinv` (V grep: no `clearinv` in internal/scenario or cmd/d2scenario). Fix needed (Go, outside this card): emit `debug clearinv` (and `debug unequip` of occupied tier slots) before the tier's gives on a from_save hero, ledgered as SETUP. A gear run was therefore not obtained; no label SETUP-EQUIPPED result exists. Second seed not run.

## 6. Proposals
1. Gear-tier staging: add `clearinv` before the worn seeds (above); then run `loadout.earnedandy-t18-stage` (row text kept in the scratch dir, copy it into loadout.json when the fix lands) to test the retreat at Andariel.
2. Held-back reason log for the Andariel chunk (fix B).
3. Decide whether the earned bot may wear found body armour (gear.decisions) or the gate's `torso` item is removed for the earned row; until then "uncheated bot kills Andariel" cannot pass for the Paladin.
4. A split emitter (one line per quest done: game tick, clvl, kills, deaths, potions, gold) would remove the +-20 minute error of section 2.
