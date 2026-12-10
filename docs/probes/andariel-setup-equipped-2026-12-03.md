# SETUP-EQUIPPED Paladin at Andariel, accelerated lockstep, 2026-12-03 (branch andysetup)

> status: current (section 8 is the andyfix re-run after the fixes), ONE seed (13), no result file: every run was stopped by me, so `d2splits compare` had no `results.json` and the tables below are read from the bot logs. Tags: V = read this run from the bot log, board snapshot, taps log or cheats file (`<lab dir>/andysetup/out*` on the worker host), S = derived, U = not shown. Follows [earned-paladin-andariel-accel-2026-12-03.md](earned-paladin-andariel-accel-2026-12-03.md), whose section 5 was blocked at seeding.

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

## 8. Re-run after the andyfix fixes (card andyfix, tip see the card; V from `out2` bot log, taps log and cheats file on the worker host)
Fixes (all data or small, tests offline): (a) the gear tier carries a `kit` list in `data/gearTiers/<class>.json` (3 antidotes `yps`, 1 portal scroll `tsc`, both classes, all tiers; kind `kit` seeds after the gear, each a ledgered `debug give`); (b) cause of "7 visits, 0 antidotes": TWO gaps. The gate chores step (`StepChores`) only needs healing potions, so a gate that failed on antidotes inserted a step that skipped itself and the quest parked after 3 tries (`task/gate.go choresStep` now also needs it while antidotes are short and 150 gold are on hand); and the potion trips of the resource policy (`withRouteKit`) never set `Antidotes`, only `fullChores` did (now they do inside the antidote window). (c) AutoTick had one caller (the campaign tick); the level goals' start gate (`boardPreemptsWhy`) now runs it too, so a `reach:N` hero starts the act boss itself when the act gate holds (smaller than tapping in the row, and it is the user decision of 2026-12-02: the board follows the auto-questing knobs). Also `taskActs.ToTown` polls so the step confirms on the town snapshot (the lockstep run parked Andariel on "home ran but is still needed" three times in 0.3 s).
Row `loadout.andyfix-t18` (scratch dir, repo rows unchanged): clone `pal-canary-clvl20` + `pre.gear_tier Paladin/T18`, no boss tap (taps den, burial, act1_done only), seed 13, lab d2d `rebase-20261130-d7e6d776`, nice 19, label SETUP-EQUIPPED. Seeding: 20 cheats lines (clearinv, 7 gear give+equip, 4 kit gives, `runstart`), nothing after it: `writes after start: 0` (V, last line of the cheats file). Both kit gives worked (V: give replies and the pack read).
| step | result (V) |
|---|---|
| act gate | `act gate met` at once; first countdown cancelled by a fight, second one started |
| auto start | `quest auto-started ... sisters_to_the_slaughter/andariel away=false` with no tap (run 1 and run 2) |
| kit gate | passed; the 3 antidotes were in the pack, the visit bought healing potions and the boss purse |
| attempt | `Kill Andariel` step ran twice in Catacombs 3/4: first aborted by the potion gate (`carry 4 of 6`, a crowd on the way), second reached her (`boss view` lifePct 100, then 73) and a `combat kill monster=Andariel boss=true` line followed at 17:37:03 |
| deaths | 0 |
| `boss.retreat` | 0 lines (never needed) |
| splits | the four pre-splits only (`pre=true`); NO Andariel split line and no `Entered Lut Gholein` |
Open (not fixed here): after the kill the board parked the chunk with `gave up after 3 tries: all steps done but the quest does not read as finished (waiting for the save or memory)` (3 passes inside 0.3 s wall, `questboard.go` idle branch), the Act 1 tap showed `act1_done/sail_east` ready afterwards, but the hero kept levelling in Act 1 and never sailed. U whether the kill line is the real Andariel kill (the quest flip was never seen) or a clone. `d2splits compare` was not run: I stopped the run after about 4 wall minutes (no `results.json`). A fix candidate: count the "does not read as finished" failure only after a wall or virtual gap longer than the save write, or re-read the quest flag before parking.

## 9. andyfix2: the park explained and fixed, Paladin run through Act 2 (V from `out4`, seed 13, EXPLORATORY, SETUP-EQUIPPED)
Cause of the park (V): Andariel WAS dead. `boss run killed=true`, `boss view lifePct 0 mode 12`, loot 15, memory quest word `sisters_to_the_slaughter=0x201a`. That word is the objective-met state (the Warriv talk, not the kill, sets the done bit; docs/d2d-probes.md: dead is 0x200a, talk makes it 0x2009). The chunk `sisters_to_the_slaughter/andariel` has `ends: auto`, so it waited for a Done read that only the hop produces; `act1_done/sail_east` already read ready. The first guess (a save-write lag) was wrong: a 90 s virtual settle window (kept, harmless, `boardDoneSettle`) did not change the park. Fix: `questboard/state.go deriveChunk`: a boss chunk with `ends: auto` is Done when the quest word is Pending at an exact tier; `smAutoFinish` then closes the stale run and the tapper starts Sail east. Tests: `TestBossChunkDoneWhenObjectiveMet` (data driven), `TestQuestBoardDoneButUnfinishedSettles` (two classes).
Run (same row as section 8, bot at the andyfix2 tip, stopped by me once Act 2 was entered, so no `results.json` and `d2splits compare` was not run; the split lines are read from the bot log):
| item | value (V) |
|---|---|
| writes after start | 0 (last cheats line is `runstart`) |
| auto start | `quest auto-started` sisters_to_the_slaughter/andariel, no tap |
| Andariel split | `id=andariel pre=false saved=true min=15 clvl=20 kills=115 deaths=0 potionsUsed=9 gold=290290` (EARNED levels, gear SETUP-EQUIPPED T18) |
| deaths | 0 |
| `boss.retreat` | 0 lines |
| after the kill | `auto-finish ... the stale run was closed`, taps `sail_east` start and hand-in HTTP 200/202, `Entered Lut Gholein` 3 s after the split |
Not done: a second seed and the Sorceress run (the box was busy and the fix cycle took the time); a full run to the 3000 minute budget; `d2splits compare`. The gear is not earned, so this says the board and boss logic reach Act 2 from clvl 20 with the T18 kit, not that the earned Paladin can.
