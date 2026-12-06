# Barbarian Andariel levers 1 to 3 (card barbsmelevers, TASK-2470, 2026-12-06)

Author: Claude (agent barbsme). Status: levers built and tested offline; the paired lab measurement was read (V) but is PARTIAL: all three jobs were stopped by the PC owner-activity watchdog after 6 to 8 of 16 seeds. Tags: V = run or read in this card, S = another doc, U = unverified.

## What changed (V: go test ./internal/combat, preflight clean)
- Lever 1, portal first. Profile block `safety` (`internal/combat/safetyrule.go`, data in `internal/combat/classdata/profiles.json`): `crowdN` 4 and `crowdPortalPct` 45 on the four Barbarian profiles replace the knobs `combat.crowdN` (8) and `combat.crowdPortalPct` (70) for that profile only. The decision code is the existing `crowdDecide` and `meleeCastGuard` (portal, else drink, else chicken); nothing was duplicated. Chicken stays the last resort (`combat.chickenPct` 25), the potion line stays crowd 65. A class without the block keeps the knobs. Why: the logged Catacombs 4 crowds are 4 to 7 hostiles, below the global 8, so the crowd rule never ran (S docs/probes/barbarian-andariel-2026-12-05.md section 1).
- Lever 2, Howl. `MarkRule` gained `minNear` and `maxLifePct` (self rows only); the Barbarian profiles carry a self row Howl (radius 6, minNear 4, maxLifePct 85) run by the existing mark driver (`combat.deliveryUpkeep` 2, the default). Default and warcry profiles got Howl in their layout (f3, f7). Battle Cry and War Cry as crowd rows were NOT added: Battle Cry has no skills.json row and capability driver "none" (data/capabilities), and the Normal table never buys it (needs Taunt); War Cry is already an attack in the warcry profile. Barbarian is now a side-loop class (`SideLoops`), the slot test was updated.
- Ships ON, no knob, no dark-launch row (cap untouched).
- Tests on two classes: `TestSafetyRulePortalFirst` and `TestMarkCrowdGate` run the Barbarian profile and a second class (a block or a Cloak row with the same gate); the Sorceress profile is asserted unchanged.

## Lever 3, Akara stock (V)
`go run ./cmd/mpqcat /tmp/d2mpq 'data\global\excel\Misc.txt' name code level levelreq cost AkaraMin AkaraMax` this run: of the healing and mana potions only `hp1` (Lesser/Minor Healing) and `mp1` carry `AkaraMin`=`AkaraMax`=1; hp2 to hp5, mp2 to mp5 have no Akara columns; every potion row has level 0 and levelreq 0 and the vendor columns have no difficulty or character-level part. So the review's doubt is not borne out by the table: Akara stocks Minor only, in Normal and in the later difficulties (V for the table, same as docs/research/akara-potion-stock-2026-12-03.md, which this confirms). Not read from a live shop at clvl 18 (U for the lab d2d shop against game.exe; S docs/probes/tools-trade-2026-11-22.md says a Light Mana potion was bought once, which is not Akara: U where). Light Healing needs Act 2 (Drognan, Lysander).

## Measurement (V for the numbers below, PARTIAL)
Cell: `bossarena -class Barbarian -axis level -values 22 -build barbarian_melee_normal30 -gear auto -merc on -retreat on -belt hp1,hp1,mp1,mp1 -from-town -budget 45 -seeds 7400..7415`, 16 paired seeds registered before any run in `data/seeds/heldout.d/barbarian.json` key `barbarian_andariel_levers`, Windows PC lab (the Macs were full: M4 5 of 4 slots, M1 2 of 1), runner-judged. Jobs (results stay on the PC until fetched, `tools/labwin.sh fetch JOB ~/.cache/barbsme/NAME`):
- A/A arm 1, base commit 006757554 (before the levers): v20261206-053538-3549270
- A/A arm 2, same base commit, same seeds: v20261206-053609-3554149
- levers arm, commit of this branch: v20261206-053632-3558107
To read: `go run ./cmd/d2scenario bossarena report -json DIR/out` per arm, then compare per seed: chickens, Andariel life at end, anim_lock seconds (`d2why`), hostiles near, kills; confirm `writes after start: 0` from the ledgers (`no_writes` assertion). The three jobs ran concurrently (3 slots) rather than A/A strictly first; the A/A pair is still read before the levers arm. Setup is CHEATED: mechanics and direction only.

## Result (V: read with `d2scenario bossarena report -json`, fetched to ~/.cache/barbsme/{aa1,aa2,lev})
All three jobs ended rc 143 `stopped: owner activity (winpc busy: free ram 7 GB < 8 GB)`; seeds 7400..7407 (levers, A/A 1) and 7400..7409 (A/A 2) have a result, 7408 to 7415 mostly not run. Judged seeds exclude void ones (7401 never reaches a boss decision in every arm: no boss run line; the last seed of each arm was stopped). writes after start: 0 on every judged seed (`no_writes` assertion, all arms).

| arm | judged n | kills | deaths | lowest life % | mean potions | mean trips | boss tries | safety decisions (chicken / crowd-retreat / town-portal) |
|---|---|---|---|---|---|---|---|---|
| A/A 1 (base 006757554) | 6 | 0 | 0 | 32 | 12.2 | 1.5 | 13 | 15 / 10 / 0 |
| A/A 2 (same) | 7 | 0 | 0 | 30 | 11.6 | 1.7 | 15 | 19 / 11 / 2 |
| levers | 6 | 0 | 0 | 39 | 16.8 | 2.3 | 19 | 14 / 11 / 1 |

Per seed `hits_taken` (A/A 1, A/A 2, levers): 7400 10/10/61; 7402 48/210/39; 7403 38/46/7; 7404 44/72/61; 7405 132/7/191; 7406 38/115/218. The same seed differs by up to 200 hits between the two identical A/A arms (7402: 48 vs 210, 7405: 132 vs 7), so per-seed numbers are noise at this n (engine timing is not deterministic across runs). `anim_lock` seconds and `hostiles near` were NOT extracted (no d2why run; U).

Reading: (1) no arm killed Andariel and none died, so kills and deaths cannot separate the arms; (2) the levers arm is NOT clearly worse than the A/A spread (lowest life 39 vs 30 to 32; potions, trips and hits are higher but A/A 2 alone ranges 7 to 210 hits); (3) it is not clearly better either: chicken exits 14 vs 15 and 19, so portal-first did not replace chickens. Town-portal fired once in the levers arm (and 0 and 2 times in the A/A arms, i.e. also without the lever): the Barbarian often has no portal scroll (`has portal 0`, plan buys portal x1 in town), which caps lever 1. Howl fired (57 log lines in the levers arm, 0 in A/A). Verdict: levers are inert to mildly noisy on this cell, not harmful beyond noise; no fallback knob or revert added. A real read needs the other 8 to 10 seeds (rerun when the PC is idle) and a portal-scroll supply for the Barbarian profile. Setup is CHEATED: mechanics and direction only.
