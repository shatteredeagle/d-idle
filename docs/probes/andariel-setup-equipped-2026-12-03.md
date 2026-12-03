# SETUP-EQUIPPED Paladin at Andariel, accelerated lockstep, 2026-12-03 (branch andysetup)

> status: current, ONE seed (13), no result file: every run was stopped by me, so `d2splits compare` had no `results.json` and the tables below are read from the bot logs. Tags: V = read this run from the bot log, board snapshot, taps log or cheats file (`<lab dir>/andysetup/out*` on the worker host), S = derived, U = not shown. Follows [earned-paladin-andariel-accel-2026-12-03.md](earned-paladin-andariel-accel-2026-12-03.md), whose section 5 was blocked at seeding.

## 1. Result in one paragraph
The stagefix seeding works (V: `debug clearinv`, then give and equip of all seven T18 slots, 15 ledger lines, `runstart`, nothing after). The hero wore the full kit (`worn at zone entry` has slots 1, 3, 4, 5, 8, 9, 10; the torso is filled). Andariel was STILL never attempted, for two other reasons that earned runs hide: (A) the board never auto-starts a boss under a `reach:N` goal; (B) when a Start tap does start her, the quest kit gate parks her at once on `0 antidotes < 2`, because the staging `clearinv` removed the clone's antidotes and the bot's town visits never bought any. No kill, no death, no `boss.retreat`. Outcome: STALLED at the antidote kit gate, 0 attempts that reached the catacombs.

## 2. Setup (V)
- Label SETUP-EQUIPPED. Row (scratch scenario dir, repo rows unchanged): `pre.from_save pal-canary-clvl20` (played clone, clvl 20, Den, Cain, Blood Raven and Countess done) plus `pre.gear_tier Paladin/T18`, `hero_profile banked`, `goals reach:30`, `quests.board 1`, seed 13, budget 3000 virtual minutes, 240 wall. T18: Grand Scepter, Steelclash (q7), Chain Mail, Full Helm, Bracers (M), Chain Boots, Belt (M). `writes after start: 0`: the cheats file ends at the `runstart` line (V, all runs).
- Command (through `tools/agentrun.sh andysetup`, nice 19, lab d2d `rebase-20261130-d7e6d776`, bot at origin/main 0317722ef, which has stagefix, saveAtSplit and the splits emitter): `tools/provingground/run.sh -dir <scratch> -id <row> -class Paladin -seed 13 -parallel 1 -out <dir>`. Character: runner-named `Doofer` (registered in test-characters.md). No live instance was driven; Proving Ground slots only.
- Acceleration: lockstep, about 17 to 25 game minutes per wall minute here (V, 457 game minutes in about 27 wall minutes at load 7).

## 3. Runs (V)
| run | row difference | what happened |
|---|---|---|
| 1 `loadout.andysetup-t18` | taps den, burial, act1_done (the board must start Andariel by itself) | 266 game minutes, clvl 20 to 21, 0 deaths. The Andariel chunk read `ready` the whole time and was never started. NO `act gate unmet` line (the gate was met, silent by design) and no `quest auto-start` line of any kind. |
| 2 `-t18-tap` | taps add `tools_of_the_trade` and `sisters_to_the_slaughter` | Smith tapped; the hand-in failed 3 times (`town: the item did not change after the pick: Chain Boots`, imbue pick `imbue:best`), the chunk went `blocked`, and the tapper then never tapped Andariel (a hand-in is still pending). Stopped. |
| 3, 5 `-t18-nosmith` | taps: den, burial, sisters_to_the_slaughter, act1_done | Andariel tapped at once, accepted, then PARKED in under 1 s: `gave up after 3 tries: needs_attention: quest.sisters_to_slaughter/to-catacombs: not ready: 0 antidotes < 2`. Run 5 went on 457 game minutes at clvl 20 (xp 649k to 659k), 6 town visits that bought only town portals (and once potions), 0 antidotes, park never lifted, 0 deaths. Stopped by me. |
| 4 (refused) | added `pre.items` antidotes | the runner refuses setup items together with `from_save` ("a changed hero is CHEATED"), so the kit cannot be topped up in setup. |
| splitcheck `-splitcheck` | fresh Paladin, EARNED, tap den only, 120 min | see section 5. |

## 4. Splits (V from the `split` lines; EARNED columns are not comparable with the earned run)
| split | game min | clvl | note |
|---|---|---|---|
| Den, Cain, Blood Raven, Countess | pre (done in the clone) | 20 | `pre=true`, deltas 0, `saved=false` by design |
| Smith | not reached | | run 2 only: tapped, hand-in blocked (imbue) |
| Andariel | not reached | | parked at the kit gate (run 3, 5) |
Fresh-hero splits for comparison: only Den (section 5). `d2splits compare` was not run: it needs a finished `results.json`.

## 5. saveAtSplit live check (splitsave): PASSES (V)
Fresh Paladin, d2d lockstep, row `loadout.andysetup-splitcheck` (copy of `loadout.paladin-andariel-board`, tap den only). Bot log: `split save ok id=den`, then `split ... id=den pre=false saved=true min=36 clvl=5`. The `.d2s` mtime (17:20:32.138) is 8 ms before the log line: the file is written at the quest flip. `d2splits snapshot -log <bot.log> -split den ...` printed `clvl 5, game minute 36, label EARNED` and the manifest says `lag_min: 0` (cold dir not mounted here, so the root was a scratch dir under the lab dir). The "not run live" caveat in docs/splits.md can be removed.

## 6. Findings
1. Auto-start gap (V code and log): `AutoTick` has one caller, `boardStep` (internal/bot/questboard.go), reached only when a chunk is already accepted (`boardPreempts`) or under a campaign goal. A `reach:N` hero with no tap never calls it, so `loadout.paladin-andariel-board` ("the board starts Andariel itself") cannot pass; the earned run's "Andariel never started" was therefore not only the torso gate. The act gate lines (`act gate unmet`) appear only when the gate is evaluated and short; none appeared (gate met, silent).
2. Staging wipes the kit (V cheats file: `debug clearinv` first): the clone's antidotes and pack are gone. The tier code leaves the belt (9 potions stayed).
3. The bot does not rebuy antidotes in these visits (V `shop: visit` x7, none bought). U for the cause: `antidotesWanted()` is only set in `fullChores` (internal/bot/loop.go); the visits seen were other plans. A fix is a Go change outside this card.
4. Smith imbue hand-in fails on a worn Chain Boots (V run 2). Unknown whether it fails on any item (U), possibly the d2d imbue verb.
5. A parked Paladin boss waits for +2 levels (data autoRetry); at about 100 XP per game minute at clvl 20 that is not reachable inside the cap (U for the exact XP).

## 7. Proposals (no code written)
- Add antidotes to the gear-tier staging (a kit list in `data/gearTiers/paladin.json`, or let `pre.items` coexist with `from_save` when the tag is already SETUP-EQUIPPED).
- Make a town visit buy `antidotesWanted()` for every plan, or give the Andariel kit gate a restock step before it parks.
- Decide the row: either tap `sisters_to_the_slaughter` in `loadout.paladin-andariel-board` or call `AutoTick` from the level-goal path.
