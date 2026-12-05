# Dynamic fidelity: Andariel on the original game.exe against d2d (card fiddyn, 2026-12-04)

> status: done with deviations (section 6); the bolt and cadence deviations are explained in section 8 (follow-up of the same day: they come from the crowd, not from her think).  Run on the night of 2026-12-04/05: 13 valid game.exe windows, 10 d2d windows at the matched spot (and 10 at the planned 6 cells as a sensitivity set). The hero stood in a crowd of 16 to 29 other monsters in every game.exe window, so the damage and poison parts could not be measured and every cadence and missile difference below is confounded by that crowd. Owner approved 2026-12-04 the dynamic experiment of [boss-fidelity-2026-12-04](../research/boss-fidelity-2026-12-04.md) section 5(b)/(c), parts 1 to 4. Mechanics and engine comparison only: every hero here is CHEATED/IMPOSSIBLE (life 8,000 by SETUP write), so nothing here is evidence about balance, pace or any gate level. Tags: V = observed in this card (say how), S = another doc, U = unverified.

## 1. Verdicts (corrected 2026-12-05; from `tools/fiddyn/analyze.py`)

**RETRACTED:** the first verdicts of 2026-12-05 ("attack-start cadence: d2d 15 percent shorter", "gap between melee swings: d2d 19 percent shorter", "game.exe throws bolts, d2d none") were a setup difference, not an engine difference. The game.exe arm had a crowd of 16 to 29 other monsters round the hero that blocked her path; the d2d arm had none. With the same kind of crowd on d2d (section 8) those differences disappear. Do not cite them.

Corrected table, game.exe (13 windows) against d2d with the same crowd (10 windows, seeds 41-50); the first column shows what the first comparison said:

| measure | corrected verdict | (retracted first verdict) |
|---|---|---|
| Attack-start gap | equivalent in the mean: 37.4 against 37.8 frames (ratio 1.01); the script still prints KS "distribution differs" because of the spray length below | d2d 15 percent shorter |
| Melee swing (A1) duration | equivalent, 16.0 and 16.0 frames | equivalent |
| Gap between melee swings | equivalent in the mean (ratio 1.05, wide interval); against d2d without a crowd and only the 8 melee-engaged game.exe windows: 46.0 against 46.2 | d2d 19 percent shorter |
| Spray duration | **deviates, real, small**: 19 frames on game.exe (215 of 226), exactly 18 on d2d (290 of 290); the next action 34 against 33 frames after a spray; under 1 percent of her damage rate | deviates by one frame |
| Gap between sprays | mean ratio 0.93 to 0.98 depending on the arm, distribution differs (follows from the spray length) | distribution differs |
| Bolts launched | equivalent in kind: 3.13 against 3.34 per 1,000 frames with the crowd (ratio 1.07, interval too wide for the word "equivalent"): 5 of 13 game.exe and 5 of 10 d2d windows are blocked and throw 22 to 32 bolts, the rest none | d2d throws none |
| Spray clouds launched / ending near the hero | not enough data to call (tracking differs between engines; share 0.64 against 0.60) | d2d 38 percent fewer |
| Damage per hit | not enough data (no clean game.exe window) | same |
| Poison, potion, antidote | not enough data (no clean game.exe window, no potion actions on game.exe) | same |

The only engine difference found is the one-frame spray. Read section 6 for the deviations of the setup and section 8 for the evidence.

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

Commands: game.exe windows `tools/fiddyn/game-window.sh gN 15` (loop g4 to g16, run through `tools/agentrun.sh`), d2d `tools/fiddyn/macrun.sh -n 10 -s 21 -r 3 -P -a none` (matched) and `-n 10 -s 11` (planned 6 cells, belt actions), judge `python3 -I tools/fiddyn/analyze.py --game GAME --d2d D2D`.

**What was run.** game.exe: 13 valid windows (g3 to g10, g12 to g16), 0 VOID by the rule, 3,000 frames each, 25.0 frames per wall second in every window (V, from the frame counter at 0x007a0498 found by `findframe`, 25.27 per second over 4 s), 0 to 6 frames missed. Not counted: g1 (rehearsal, 28 other monsters, she never woke), g11 (the arrival failed, no file). d2d: 10 windows at 3 cells (seeds 21-30, the matched set), 10 at 6 cells (seeds 11-20), all valid, `writes after start: 0`. game.exe `writes after start`: every window's setup writes (life by `setstat`, the run marker, god mode ended before the marker) are in the worker host's ledger under run id `fid-gN`; the window itself wrote nothing (the logger has no write path).

**Table** (the judge's output, matched d2d set):

| measure | windows game/d2d | n game/d2d | mean game | mean d2d | ratio d2d/game | 95% interval | KS p | verdict |
|---|---|---|---|---|---|---|---|---|
| cadence: attack_gap (frames) | 13/10 | 992/906 | 37.4355 | 31.6336 | 0.845 | 0.73 to 0.94 | 0.0 | deviates: d2d lower by 15 percent (ratio 0.85, interval 0.73 to 0.94) |
| cadence: dur_A1 (frames) | 13/10 | 641/621 | 16.0016 | 16.0 | 0.9999 | 1.00 to 1.00 | 0.9994 | equivalent |
| cadence: dur_SC (frames) | 13/10 | 361/290 | 18.9806 | 18.0 | 0.9483 | 0.95 to 0.95 | 0.0 | deviates: distribution differs (KS p 0.000), mean ratio 0.95 inside the band |
| cadence: gap_A1 (frames) | 13/10 | 631/614 | 57.3883 | 46.2101 | 0.8052 | 0.65 to 0.95 | 0.0 | deviates: d2d lower by 19 percent (ratio 0.81, interval 0.65 to 0.95) |
| cadence: gap_SC (frames) | 13/10 | 348/282 | 102.0776 | 97.1986 | 0.9522 | 0.86 to 1.05 | 0.0 | deviates: distribution differs (KS p 0.000), mean ratio 0.95 inside the band |
| damage per hit, all (life points) | 0/10 | 0/1846 |  |  |  |  |  | not enough data (windows 0/10, elements 0/1846) |
| damage per hit after her A1 (life points) | 0/10 | 0/485 |  |  |  |  |  | not enough data (windows 0/10, elements 0/485) |
| damage per hit after her SC (life points) | 0/10 | 0/1351 |  |  |  |  |  | not enough data (windows 0/10, elements 0/1351) |
| hits per window | 0/10 | 0/10 |  |  |  |  |  | not enough data (windows 0/10, elements 0/10) |
| net life loss per second between hits, no potion (life/s) | 0/10 | 0/10 |  |  |  |  |  | not enough data (windows 0/10, elements 0/10) |
| net life loss per second between hits, after the healing potion (life/s) | 0/0 | 0/0 |  |  |  |  |  | not enough data (windows 0/0, elements 0/0) |
| net life loss per second between hits, after the antidote (life/s) | 0/0 | 0/0 |  |  |  |  |  | not enough data (windows 0/0, elements 0/0) |
| missiles launched per 1000 frames, bolt | 13/10 | 13/10 | 3.13 | 0.0 | 0.0 | 0.00 to 0.00 | 0.2939 | deviates: d2d lower by 100 percent (ratio 0.00, interval 0.00 to 0.00) |
| missiles launched per 1000 frames, other | 13/10 | 13/10 | 86.1804 | 53.5172 | 0.621 | 0.52 to 0.74 | 0.0 | deviates: d2d lower by 38 percent (ratio 0.62, interval 0.52 to 0.74) |
| share of bolt missiles that end within 12 subtiles of the hero | 5/0 | 118/0 |  |  |  |  |  | not enough data (windows 5/0, elements 118/0) |
| share of other missiles that end within 12 subtiles of the hero | 13/10 | 3249/1552 | 0.6362 | 0.7017 | 1.1029 | 0.81 to 1.42 | 0.0002 | deviates: d2d higher by 10 percent (ratio 1.10, interval 0.81 to 1.42) |

Valid windows: game.exe 13, d2d 10. VOID windows: game.exe 0, d2d 0.

**Sensitivity**: d2d at the planned 6 cells gives the same picture (attack-start gap 31.6 frames, ratio 0.84; bolts 0 against 3.1).

**Her behaviour at the spot (the owner's question; the answer in this paragraph is RETRACTED, see section 8: the difference came from the crowd in the game.exe arm).** On game.exe she DOES throw poison bolts after the first frames (118 in 5 of the 13 windows, class 203); on d2d she throws one in the first frames and then walks up and melees. That is a real difference at this spot, but the spots are not equal (section 4).

**What differs from the plan (all decided before the first measured game.exe window, after the rehearsal; amendments in `data/seeds/heldout.json`):**
1. The game.exe hero stands 15 subtiles (3 cells) from her, not 30: at 28 subtiles she never woke (rehearsal g1, a wall between), so the hero was Teleported to 15. The matched d2d set uses 3 cells; the 6 cell set is kept as a check.
2. Catacombs 4 holds 50 or more awake monsters round her; the bot's combat killed about 3 per 40 s and clearing woke and killed her (rehearsal g2). Windows with other monsters near are therefore valid for cadence and missiles and excluded from damage and poison (rule amended in `void_rule`). Every game.exe window had 16 to 29 monsters within 40 subtiles; the d2d level is cleared of everything but her. This crowd can delay her (she walks round it) and it hurt the hero (8,000 life fell to about 3,600 in a window), so the cadence ratio 0.85 is NOT a clean engine difference.
3. No potion or antidote actions were run on game.exe (the belt was spent in the rehearsals and the potion part needs a clean window anyway); the 3,000-frame d2d matched windows also had none.
4. The game.exe hero lost its staff and its potions in rehearsal deaths (3 deaths, each costing a rebuy); it had no weapon in the windows. A staff has no defence.
5. Hero life 8,000 by `setstat` before the marker; god mode (a ledgered SETUP cheat, ends before the marker) carried the hero through Catacombs 2 to 4 by Teleport; it needs max life 57 (the god guard refuses above 6,000), so every game restored it first (`d2cheat restore maxlife=57`).
6. The game.exe spray reads as mode SQ where d2d prints SC; the judge maps SQ to SC (U that they are the same action: both last 18 to 19 frames).

**Not measured / U:** damage per hit and poison on game.exe (needs a room without the crowd; the d2d `debug kill` has no game.exe twin), potion and antidote effect on game.exe, whether the crowd or the engine makes the cadence and bolt differences (next step: a d2d window with the same crowd, `debug spawn` 20 monsters round the hero, or a game.exe window after the crowd is killed from outside her wake radius).

## 7. Dead ends and open questions

- The d2d `debug missiles` index is not stable between frames: missile identity needs distance matching (analysis does it for d2d; game.exe uses unit ids).
- `debug give ... belt` answers "no belt box" while the starting four potions fill the belt (V): clear the belt first.
- The frame counter of game.exe is not known: `fiddyn findframe` must find it on the first rehearsal (U).
- `tools/live.sh fiddyn ...` would default to i0 (not in instances.conf): always set `D2_INSTANCE=i5`.
- Whether `fiddyn arrive` (a copy of cmd/bossrun's nav and combat setup) reaches Catacombs 4 and how long it takes: U.
- Combat in Catacombs: the bot kills about 3 monsters per 40 s with Fire Bolt 8; walking is blocked by the crowd at the arrival arch (pinned), Teleport (the key must be wired: `nv.TeleportKeyFn = cb.TeleportKey`, bossrun does not) is what works.
- `tools/live.sh` drops empty arguments (`-act ""` swallowed the next flag): `-act none`.
- The god-mode guard refuses a max life above 6,000: the 8,000 pool is written only after god mode ends.
- A killed `arrive` job leaves god mode on without a marker: `d2cheat restore maxlife=57`.
- Process note: one `pkill -f` was typed by mistake against my own window script (against the rules); it only stopped that script and nothing else.
- To rerun: `tools/fiddyn/game-window.sh gN 15` with i5 up (`tools/game.sh start i5`, helper, `oog "start Fiddy"`).

## 8. Follow-up 2026-12-05 (day): why the bolts and the cadence differed

Method (d2d and existing data only, no new game.exe run): (b) per window, her distance to the hero, share of frames in WL and A1, bolt episodes, from the 13 game.exe windows; (a') a d2d arm with the same kind of crowd (`fiddyn d2d -crowd 20 -crowd-mon 22`, 20 monsters of class 22 spawned round the hero before the marker, matched spot 3 cells, seeds 41-50, Mac lab, 10 windows, `writes after start: 0`), judged by the same script.

**Finding 1, the bolts and the shorter cadence come from the crowd (V, data).** In 8 of the 13 game.exe windows she stands at 3 to 4 subtiles from the hero for the whole window (melee reach), makes 0 bolts, and spends 29 to 40 percent of the frames in A1: the same as d2d without a crowd (2 to 4 subtiles, 0 bolts, 32 to 37 percent A1). In the other 5 windows she hovers at 5 to 12 subtiles, spends 18 to 30 percent of the frames walking (WL) and throws 7 to 32 bolts: her path to the hero is blocked by the other monsters, so the think is in its NOT-in-melee branch (static rule: roll < p2 stand, p3 then p4 spray else bolt, rest walk). The d2d arm with 20 monsters shows the same split: 5 of 10 windows adjacent (0 bolts), 5 blocked (dist 5 to 15, WL 11 to 28 percent, 22 to 28 bolts). Judged by the script, game.exe (13) against d2d with a crowd (10): attack-start gap 37.4 against 37.8 frames (ratio 1.01), bolts 3.13 against 3.34 per 1,000 frames (ratio 1.07, interval too wide to call equivalent), spray-cloud share ending near the hero 0.64 against 0.60. Only the 8 melee-engaged game.exe windows against d2d without a crowd: attack-start gap 31.9 against 31.6 (0.99), melee swing gap 46.0 against 46.2 (1.00), melee duration 16.0 against 16.0, bolts 0 and 0. So the first run's "d2d 15 percent shorter" and "no bolts in d2d" were a difference of setup (a crowd in one arm), not of her think or her walk-in time: no integration deviation of the think, the walk, the melee reach or the bolt branch is shown, and none needs a fix. (The static review's 3,830 of 3,830 think cases are consistent with this.) U: the think inputs per tick (the p1 to p4 rolls) were not logged on either side; the explanation rests on distance, mode shares and the bolt counts.

**Finding 2, one real small difference: the spray is one frame longer on game.exe (V, data).** Spray (SQ on game.exe, SC on d2d) lasts 19 frames in 215 of 226 game.exe cases (18 in 8, 20 in 3) and exactly 18 in all 290 d2d cases; the next action after a spray follows 34 frames after its start on game.exe (217 of 718 attack gaps) and 33 on d2d (287 of 906). The melee swing is 16 frames and the gap after it 31 frames in both engines, so the reading method has no lag of its own (a lag would show on A1 as well). This contradicts the static review's "spray ends +18, next think +33" (the rule it read gives 18 rows). Size: 3 percent on the sprays, which are about 20 percent of her actions: under 1 percent of her damage rate. Candidate fork fix (not applied, nothing in the fork was touched): make the sequence mode (the spray's SQ) end one tick later than its row count, in the place the fork files `mode_until` for a sequence (ai.cpp, `set_mode`, the sequence branch named in the static review Q7). Differential to write first: the static card's Q12 (`fids_modes_gen.py`, modes NU, WL, GH, A1, SC, SQ for class 156 through the fork's `mode_rates.py game` and `test_mode_rates`) was never run; if its SQ case shows the end tick 18 on both sides the data above points at a game.exe step the static read missed (e.g. the sequence's final row), and the fix needs that run before it is made. Rule: a fix only when the differential shows mismatches before and none after, private remote only, pushed the same day, nothing upstream.

**Still open:** damage per hit and poison on game.exe (still needs a window with the crowd killed, or the same crowd on both sides with hits attributed by attacker; the d2d crowd windows hit the hero too, so attribution by mode is the next lens); potion and antidote on game.exe; the per-tick think inputs; the merc target-choice case (no merc in any arm).
