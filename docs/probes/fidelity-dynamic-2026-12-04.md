# Dynamic fidelity: Andariel on the original game.exe against d2d (card fiddyn, 2026-12-04)

> status: PARTIAL. The d2d half is measured (10 windows); the game.exe half was NOT run: it needs the 23:00 to 07:00 EST window and this agent stopped at 19:30 EST (section 6). No verdict exists yet. Owner approved 2026-12-04 the dynamic experiment of [boss-fidelity-2026-12-04](../research/boss-fidelity-2026-12-04.md) section 5(b)/(c), parts 1 to 4. Mechanics and engine comparison only: every hero here is CHEATED/IMPOSSIBLE (life 8,000 by SETUP write), so nothing here is evidence about balance, pace or any gate level. Tags: V = observed in this card (say how), S = another doc, U = unverified.

## 1. Verdicts

Every measure: **not enough data** (0 game.exe windows). Nothing here is written by hand; the judge prints verdicts once `--game DIR` holds at least 6 valid windows.

## 2. Controls (docs/process/variable-control.md section 1, the card's `controls:`; written before any measured run)

1. **Claim**: "On a fixed standing hero 6 cells from her spawn in Catacombs 4, the original game.exe's Andariel and d2d's Andariel have (equal or different) action cadence in frames, damage per hit, net poison loss with a potion and an antidote, and missiles launched and ending at the hero." Label: CHEATED/IMPOSSIBLE hero (life by SETUP write), engine comparison only.
2. **Measured event**: a 3,000 frame window with her alive and in the list, the hero alive, no other monster within 40 subtiles, and (game.exe) a mean frame rate of at least 24 per wall second. Anything else is VOID, counted and re-run, never dropped.
3. **Hero entry state**: Sorceress clvl 18 (game.exe: save edit `level=18`; d2d: `debug stat 12 18`), starting kit only, no gear, no merc, Normal, unspent stat and skill points, hero life and max life 8,000 (SETUP write before the run marker), fresh character per arm (game.exe: one throwaway, the windows come from fresh games of that character; d2d: `--no-save` fresh each window).
4. **Gear and supply**: none. Belt [antidote, healing, healing, healing] (the starting belt of four minor healing potions; game.exe: one drunk in town and one antidote bought; d2d: `debug belt clear` then `debug give`). Nothing comes from drops.
5. **Seeds**: free. game.exe: a fresh game and map each window; d2d: seeds 11 to 20 (seeds 1 and 2 were setup rehearsals, not measured). Independent n per arm: 10 windows.
6. **Code and engine**: game.exe 1.14d build 1.14.3.71 (the instance's own files, unchanged); d2d the Mac lab engine named in the d2d RUN.txt (sha256 recorded there); logger = this branch's `cmd/fiddyn`, tip hash in the report.
7. **Clock and host**: 3,000 frames per window; game.exe real time at nice 19 on one hidden instance, the frame counter read from game memory; d2d lockstep (one tick = 40 ms, exact). Wall time is only a VOID cap.
8. **Judge**: `tools/fiddyn/analyze.py` with the criteria of `data/seeds/heldout.json` key `fidelity_dynamic`, frozen in commit 1ef631614 before any measured window.
9. **Can fail**: `tools/fiddyn/test_analyze.py` feeds synthetic windows and sees `equivalent` for equal engines, `deviates` for a 30 percent slower cadence, doubled damage and bolts that miss, VOID for a slow or dead window, `not enough data` for 3 windows (the analysis returns RED on a known-bad input).
10. **Decision rule**: per measure, equivalent / deviates / not enough data exactly as `fidelity_dynamic.pass_rule`; a deviation closes into a static item S1 to S5 of the research doc, it changes no gate level here.

## 3. Tools (all in this branch)

| tool | what |
|---|---|
| `cmd/fiddyn game` | one game.exe window: reads (never writes) hero life and poison state every poll, her mode, position and life, the missile table, the frame counter; presses the scripted belt keys through the real input channel; writes JSONL |
| `cmd/fiddyn findframe` | read only: finds the DWORD that counts frames (three reads of the writable memory, 2 s apart, keeps what rose about 25 a second) |
| `cmd/fiddyn arrive` | walks the hero (the bot's own navigator and combat, a copy of cmd/bossrun's setup) from the town to Catacombs 2 by waypoint, down to Catacombs 4, to 30 subtiles from her; sends only real input |
| `cmd/fiddyn d2d` | one d2d window: starts a fresh lockstep `--no-save` d2d, does the ledgered SETUP, writes the run marker, steps 3,000 ticks and writes the same JSONL |
| `tools/fiddyn/d2d-half.sh`, `macrun.sh` | the d2d half on the Mac lab (capacity check first, job via labrun, results under `~/maclab/runs/JOB/fiddyn`) |
| `tools/fiddyn/analyze.py`, `test_analyze.py` | the judge and its offline test |

Unit tests: `go test -p 1 ./cmd/fiddyn` (mem.Fake and fake d2d), `python3 -I tools/fiddyn/test_analyze.py`.

## 4. Setup plan for game.exe (written before any run; every step U until the rehearsal says otherwise)

All on hidden instance i5 only (`D2_INSTANCE=i5 tools/live.sh fiddyn ...`), 23:00 to 07:00 EST, nice 19, after the worker-host load check and `tools/capacity.sh --add 1` do not say NO.

1. `tools/game.sh start i5 && tools/game.sh helper i5`, then OOG `create Fiddy sorceress` (name logged in docs/probes/test-characters.md; `D2CHEAT_ALLOW=Fiddy` for the cheat tool, a decision noted in the report). `oog leave`.
2. Game stopped, save edit (SETUP, ledgered): `d2cheat --reason ... save Fiddy level=18 gold=2000 waypoints=1 skills=54:1,36:8`. Teleport (54) for the hops, Fire Bolt (36) for the combat package on the way; neither is used during a window.
3. `oog "start Fiddy"`. In town: drink one healing potion (key 1), buy one antidote from Akara (`townlive buy 148 yps`, V recipe docs/liveruns-checks.md R4); the belt is then [antidote, healing, healing, healing] (U that the shop puts it in box 0; the first rehearsal reads the belt).
4. SETUP write of life: `d2cheat --reason ... setstat unit=both vec=both stat=7 value=2048000`, then stat 6 the same (8,000 points in 24.8). Ledgered, before the marker.
5. `fiddyn arrive`: waypoint to Catacombs 2 (area 35), exits to areas 36 and 37, then GoTo the point 30 subtiles from her on the line to the hero; the walk length is U (the first rehearsal measures it; the plan allows 6 minutes per rehearsal).
6. `fiddyn findframe` once (it finds the counter; the address goes into the header and this doc), then per window: `d2cheat --reason ... runstart fidN`, `fiddyn game -frame-addr A -window gN -out ...` (3,000 frames, belt key 2 at frame 900 and key 1 at frame 1800), `d2cheat ledger --since-run fidN` must print `writes after start: 0`.
7. Fresh game for the next window: `oog leave`, `oog "start Fiddy"` (the character is the same, the game and the map are new; the hero is back in the town with its belt reduced by the two potions: the town step 3 is repeated, buy again). A window is one fresh game each, as the plan asks.
8. End of night: character alive, in town, no panel open, `d2cheat restore --maxlife N` if the save would otherwise keep 8,000 (the game writes the server unit's max life on Save and Exit), `tools/game.sh stop i5`, `tools/jobs.sh list` empty; the handoff note is kept outside the repo (the report names it).

Known differences between the arms that the analysis cannot remove (named, not hidden): (a) game.exe: she wakes while the hero walks in, so the first frames differ; the first 100 frames of every window are ignored in both arms (`warmup_frames`). (b) The d2d hero is warped to the spot and the level cleared of everything but her; the game.exe hero walks and the window is VOID when anything else stands within 40 subtiles. (c) d2d does not report the poison state of the hero: the poison measures use the net life loss between hits, the same in both arms. (d) The d2d missile list index is not stable between frames: d2d missiles are tracked by distance matching, game.exe by unit id.

## 5. d2d half

Hero = fresh `--start-class 4` Sorceress, `debug stat 12 18`, `debug stat 7/6 2048000`, `debug goto 37`, 50 ticks, `debug kill spare andariel`, `debug warp` to the first walkable cell 6 cells from her on the side of the arrival (accepted when the hero stands within 0.75 cells of it three ticks later), belt rebuilt, run marker, window. Every verb is in the ledger with `fiddyn SETUP:` and the run id; `writes after start: 0` is printed per window. V: the first rehearsal windows (seeds 1, 2) ran end to end in 1 to 3 seconds each on the Mac lab.

## 6. Results

**d2d arm (V, Mac lab engine, seeds 11 to 20, 10 of 10 valid, `writes after start: 0` each, 3,000 ticks, 1 to 3 s wall each).** Descriptive means only, no comparison yet: her attack-start gap 31.6 frames (906 intervals), A1 lasts 16 frames and starts every 43.9, spray (SC) lasts 18 frames and starts every 108.7; 151.7 hits per window on the hero of 11.4 life on average (the spray clouds hit repeatedly); net life loss between hits 5.6 per second with no potion, 5.0 after a healing potion, 3.5 after the antidote; she walks up to melee the hero (hero 6 cells away) and throws a poison bolt only in the first frames: no bolt after the warm-up in 10 windows, so the "bolts launched against hit" measure has no d2d bolt sample at this spot (the spray clouds are measured instead). Raw windows are outside the repo (1 MB each).

**game.exe arm: not run.** Rehearsal, frame counter, arrival walk and windows are all still open; the logger, the walker and the analysis were tested offline only (fake memory and fake d2d), so nothing about game.exe is V.

## 7. Dead ends and open questions

- The d2d `debug missiles` index is not stable between frames: missile identity needs distance matching (analysis does it for d2d; game.exe uses unit ids).
- `debug give ... belt` answers "no belt box" while the starting four potions fill the belt (V): clear the belt first.
- The frame counter of game.exe is not known: `fiddyn findframe` must find it on the first rehearsal (U).
- `tools/live.sh fiddyn ...` would default to i0 (not in instances.conf): always set `D2_INSTANCE=i5`.
- Whether `fiddyn arrive` (a copy of cmd/bossrun's nav and combat setup) reaches Catacombs 4 and how long it takes: U.
- To resume at 23:00 EST: section 4 steps 1 to 8, then `python3 -I tools/fiddyn/analyze.py --game GAMEDIR --d2d D2DDIR`.
