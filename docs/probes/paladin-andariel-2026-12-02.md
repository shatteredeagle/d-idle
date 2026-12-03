# Paladin to Andariel, seed 13, 3000 virtual minutes, 2026-12-02 (card palandy)

> status: one seed, full 3000 virtual minutes, RED. Tags: V = read from the run's result JSON, bot log and taps log on the worker host (`d2d-lab/palandy/s13`), S = secondary (derived), U = unverified. Follows [paladin-quests-long-2026-12-02.md](paladin-quests-long-2026-12-02.md); the row comes from card palact2 (docs/research/paladin-act2-diagnosis-2026-12-02.md).

## 1. Setup (V)

Row `loadout.paladin-act1-andariel` (the brief's `loadout.paladin-andariel`), tier nightly, 3000 virtual minutes, `boss.andarielHold` 0, tap list `den_of_evil,sisters_burial_grounds,sisters_to_the_slaughter,act1_done`. Command: `tools/provingground/run.sh -id loadout.paladin-act1-andariel -class Paladin -seed 13 -parallel 1` through `tools/agentrun.sh palandy --ttl 57600`, nice 19, lab d2d `rebase-20261130-d7e6d776`, bot commit dd0fe396f, load 7.6 at launch. Wall 10959 s (3.0 h). Writes after start: 0 (`no_writes` ok, cheats file holds only the runstart marker). No assert was changed: the two RED asserts describe the real goal and the bot genuinely missed it.

## 2. Results (V unless marked)

| field | seed 13 |
|---|---|
| clvl at min 500 / 1000 / 1500 / 2000 / 2500 / 3000 (the bot's per-minute `minute` line, 2985 lines for 3000 min, so line N is minute N within 0.5 %: S) | 17 / 20 / 21 / 22 / 22 / 22 |
| Andariel attempted | yes: 12 `boss run` lines in Catacombs 4 (area 37), minutes about 1479 to 1490 (tap at 22:38:32 wall) |
| Andariel killed | no (`killed:false` every time; 11 of 12 cancelled by `bot: safety town-portal`, 1 `left the game to survive`) |
| Entered Lut Gholein | no (0 lines; area trail max 37, never Act 2) |
| deaths | 2 (minutes 166 and 283, both clvl under 10, Act 1), none at Andariel |
| end state | clvl 22, area 23 (a tower cellar level), gold 2670 |
| asserts | RED: Andariel hand-in (0 lines), Entered Lut Gholein (0 lines), invariant potion-not-drunk (1 hit); `no_writes` ok |

## 3. Reading

- The board did offer Andariel: readiness said `too_hard` ("short of potions", "dead merc", "6 levels under the recommended 11") from minute 5 until the tap at minute about 1479 (clvl 21), when the tap forced the start (V).
- The fight was never close: each attempt lasted 25 to 63 s, life stayed 40 to 85 percent with 0 to 1 potions drunk and the safety town-portal fired each time; Andariel was at 95 to 100 percent life (V). Belt held minor healing potions only (U for the cause: the kit shop did not upgrade).
- After 12 attempts the board marked the chunk `blocked: gave up after 3 tries (to-catacombs ran 12 times)` at minute about 1490 and never retried; the hero farmed Act 1 at clvl 21 to 22 for the remaining 1500 minutes (V). Same plateau as the quests-long rows.
- Next lever (U): potion tier and merc revive before the Andariel start, and a retry after the give-up when clvl or kit improves; the row stays RED until the bot, not the assert, changes.
