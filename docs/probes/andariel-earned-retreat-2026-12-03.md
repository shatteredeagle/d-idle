# Earned Paladin to Andariel with boss.retreat on, seed 13, 2026-12-03 (card andy2)

> status: current, ONE seed, stopped by me at virtual minute 2291 of 3000 (about 3 h 3 min wall). Result: Andariel was never attempted, so the retreat knob was never exercised. Tags: V = read from the run's bot log, board snapshots and taps log on the worker host (`d2d-lab/andy2/earned-s13`), U = not shown.

## 1. Setup (V)
Row `loadout.paladin-andariel-board-retreat` (new, `tools/provingground/scenarios/loadout-retreat.json`): a copy of `loadout.paladin-andariel-board` (fresh Paladin, `quests.board` 1, `board-taps` driver with taps only for `den_of_evil,sisters_burial_grounds,act1_done`, no boss tap, 3000 virtual minutes, zero setup writes) with `trigger.knobs` `boss.retreat` 1. Rows can carry the knob, so no run flag was needed. Command: `tools/provingground/run.sh -dir tools/provingground/scenarios -id loadout.paladin-andariel-board-retreat -class Paladin -seed 13 -parallel 1 -out OUT` through `tools/agentrun.sh andy2`, nice 19, lab d2d `rebase-20261130-d7e6d776`, load 12.7 at launch. `writes after start: 0` (the cheats file holds only the `runstart` marker, V). Seed 12 was not run (the seed 13 run used the whole window and showed the board never reaches the boss).

## 2. Result (V)
| field | value |
|---|---|
| clvl over time | read at minute-line counts: clvl 16 at about 470, 19 at about 880, 20 at about 1130, 22 at about 2220 (S: line N is minute N within 0.5 %) |
| Andariel attempted / killed | no / no: 0 `boss run` lines for Andariel and 0 "quest auto-started"; tries 0, end reasons none |
| deaths | 2 (Act 1, low level) |
| the board readiness (actgates 15 / 14 melee) let it start by itself | NO. At clvl 22 `sisters_to_the_slaughter/andariel` stayed `available`; the only "auto-start held back" line is the first one (minute 5: no merc, clvl 6 < 10) and no later reason was logged (U why: the dedupe logs once per change; not found in this run) |
| Blood Raven | the tap started it at clvl 6 (minute 5); two `boss run` lines, `killed:false`; at minute ~65 (clvl 10) the board parked it "Still waiting after 60 minutes: Too hard for now: not ready: clvl 10 < 11" and never retried (state `blocked hold_timeout` to the end) |
| merc | none at clvl 22: `merc: none at clvl 22 (Paladin): act 1 rogue hire free rogue pending; no hire window reader wired, so no paid hire can happen`. The free Rogue is the Blood Raven reward, so the parked Blood Raven means no merc for the whole run |
| belt at the end | 6 healing potions (the gate needs 6, the route guard blocked two optional routes at 4) |

## 3. Reading
- This earned row never reaches the boss: the board parks Blood Raven too early, the Paladin therefore has no merc, and the Andariel readiness never holds (V: merc none at clvl 22; U whether the merc or another condition is the last blocker, the board does not log the reason after the first one). The earlier run (palandy, 2026-12-02) only reached Andariel because its tap forced the start at clvl 21.
- Compared with that run (12 tries all cancelled by the safety portal, clvl 21, no kill): no comparison is possible here, zero tries. The effect of `boss.retreat` on the earned row is still U; the arena sweep (docs/probes/bossarena-sweep-2026-12-03.md) is the only data on it.
- Proposals (not done, Go and data are outside this card): (1) a retry of a parked Blood Raven when clvl or kit improves, the same idea as the Andariel retry rule (`autoRetry`); the free Rogue unlocks the merc the Andariel gate wants; (2) log the held-back reason of the Andariel chunk again when the gate state changes (clvl, potions, merc) so a stuck run says why; (3) an earned row variant with a tap for `sisters_to_the_slaughter` plus `boss.retreat` 1 is the way to test the knob earned; it costs another 3 to 4 h.
- Wall note: 3000 virtual minutes took about 4 h at this load (about 12 virtual minutes per wall minute, slower early).
