# decomp48: monster attack cadence (L7), game.exe 1.14d vs d2d vs our bot (2026-12-09)

> status: current. Docs and `tools/emu/d48_cadence.py` only; no game, no Go change, no d2d slot, nothing pushed or posted. Source: `docs/research/act1-monster-fidelity-2026-12-04.md` section 5 rank 2 (row L7). Settled elsewhere and not redone: monster mode rate (mode_rates, 100,000 cases, 0 differ), get-hit length (hit_len, 110,836 cases, 0 differ), missile flight (decomp47). d2d read at the fork head `cbd04ef7b` (`didle/line-ci-nosndio`, read only, no C++ built). game.exe md5 2b3600c1... under upstream's emulator. Tags: V read, V run (game.exe's own code run), D (MPQ tables), S (earlier proof), I inferred, U unverified.

## Verdict

1. **The strike (action) tick matches for every Act 1 class: 0 of 3,072 grid cases differ** (V run game side; d2d side is a line-for-line Python port of `action_due_ms`, so "V run vs port", not a built d2d). Fallen A1 = strike on tick 7, mode end tick 10, at Normal.
2. **One real deviation, the mode END (D1).** d2d ends an ordinary attack mode by millisecond arithmetic (`ai.cpp:346-348`) that truncates the frame length (`40 x 256 / speed`, integer); game.exe ends it at `max(2, ceil(frames x 256 / rate))` ticks (V run, 1,632 of 1,632 A1/A2/SC cases equal this formula). At Normal stats only the **Skeleton** family differs (AnimData speed 224: game 19 ticks, d2d 18; one tick, 5 percent of the swing, d2d faster). Fallen, Zombie, Brute, Crow, Rogue, Wraith, Shaman, Arach, Archer match at Normal.
3. **It widens under any rate change** (Extra Fast uniques, auras, chill): Arach, Corrupt Archer, Quill Rat A2, Skeleton Mage, Blood Raven join at attackrate 130 or IAS 60; at chill -80 percent almost every class is one tick short. Always d2d shorter or equal.
4. **No Act 1 monster row carries IAS or cast-rate MonProp** (D: only Mephisto does in monprop.txt), so at Normal the rate is 100 percent of AnimData for A1/A2 and nothing else moves it except aura, unique mod or chill.
5. **Bot (B1):** the danger score assumes a flat 1,500 ms between attacks and the portal guard 700 ms; game cycle (mode + think delay) of the big families is 1,000 to 1,360 ms (I). No PR candidate (D1 is proven against a port, not the existing C++ harness).

## Questions

| Q | Answer | Tag |
|---|---|---|
| Q1 | **Mode start to strike.** `FUN_005a7c20` starts the mode and, for stationary modes, calls `FUN_005539b0` (`0x5539b0`): walks the AnimData record's marker bytes (`record + 0x10 + frame`) at the rate word at unit `+0x4c`; every marker value 1..4 files a type-0 event on the first tick whose position reaches that frame (jump table `0x553afc`: 1, 2, 4 file with an index counter, 3 files with index 0), then a type-1 mode-end event at `frame + n + 1` (`0x553ac6..0x553ae7`). The type-0 event calls the mode record's action callback (`FUN_005a7ba0` ignores the value; `FUN_005a7670` then melee `FUN_005a5490` or missile `FUN_005a6d50`). | V read |
| Q2 | **Rate word.** `FUN_00623f50`: A1/A2 at IAS + attackrate stat 68, clamp 15..175 percent of the AnimData speed; SC at FCR; S1..S4 of a class under 0x19a (not npc) are MOVING modes: walk base x velocitypercent (75 for monsters, so S1 plays at 75 percent of the walk base, not of its AnimData speed); other modes at stat 69 (other_animrate). d2d `rules::monster_mode_rate` is the same (S: mode_rates, 100,000 cases, 0 differ). | V read, S |
| Q3 | **Strike tick, run.** `d48_cadence.py run`: for 256 (class, mode) rows of Act 1 and neighbouring classes (modes A1, A2, SC, S1, GH those with an AnimData record under MonStats Code + mode + MonStats2 BaseW) x 12 stat sets (Normal, IAS 30 / 60, attackrate 130, other_animrate 60 / 130, FHR 40 + FCR 30, velocity 100 / 50, chill -50 / -25 / -80 percent), 3,072 cases: game.exe's `FUN_00623f50` (upstream's mode_rates rig) then `FUN_005539b0` on the real record. Strike tick differs from d2d's `frame_tick(first marker frame, 0, rate)` in 0 cases; the number of type-0 events equals 1 for every class that has one marker. | V run (game) vs port |
| Q4 | **Mode end, run.** Same cases: game end = `max(2, ceil(frames x 256 / rate))` in all 1,632 A1/A2/SC cases. d2d port: `mode_until = length_ms x 100 / (100 + pct)` ms, `length_ms = (40 x 256 / speed) x frames`; the monster leaves the mode at the first 40 ms tick with `now >= mode_until` (`ai.cpp:1973`, V read). 286 of 3,072 cases differ, all d2d one tick SHORT; at the Normal set 8 of 256 (Skeleton A1, A2, S1 rows). `mode_end_event` (`ai.cpp:351`, `frame + floor(ms / 40) + 1`) is used only by the Thorn Hulk wait (`ai/act3.cpp:53`), so its one-tick-long difference does not matter for Act 1. | V run vs port, V read |
| Q5 | **Which d2d path.** Only Council S1/A1 and Mauler A2 use the exact fixed-point deadline `deadline(frames)` (`ai.cpp:332-340`, with the comment "Verified for Council S1/A1 and standalone Mauler A2"); every other monster takes line 346-348. Its formula already equals game.exe's end for all rows (Q4), so D1's fix is to take the exact path for any attack mode. | V read |
| Q6 | **Action frame data.** d2d takes the FIRST nonzero marker byte (`gamedata_load.cpp:1342-1343`); game.exe acts on EVERY marker 1..4. No Act 1 class in the list has two attack markers in A1/A2 (D: AnimData scan; numeric-code records such as `10A1HTH` with markers at 14 and 17 belong to other codes, not checked here). | V read, D |
| Q7 | **Chill.** `FUN_0057af80` sets velocity, attackrate and other_animrate to the row's coldeffect together, so a chilled monster's A1 rate is `speed x clamp(100 + attackrate)`; d2d keeps that rate for a swing already started (no refresh, `ai.cpp:329`), game.exe the same (events fixed at mode start). Chill grid rows are in Q4's count. | V read, V run |

### Per family at Normal (game column V run; cycle = mode end + MonStats aidel (15), I)

| family (class) | A1 frames / speed | A1 strike tick, end tick | A2 strike, end | d2d vs game | cycle ms (A1) | bot danger 1500 / portal 700 |
|---|---|---|---|---|---|---|
| Fallen (fallen1-4) | 10 / 256 | 7, 10 | 8, 15 | equal | 1,000 | 1.5x slower than game |
| Fallen Shaman | 17 / 256 | 8, 17 | 12, 17 | equal | 1,280 | 1.2x |
| Zombie | 16 / 256 | 9, 16 | 9, 16 | equal | 1,240 | 1.2x |
| Brute | 12 / 256 | 5, 12 | 9, 18 | equal | 1,080 | 1.4x |
| Blood Hawk / Foul Crow | 11 / 260 | 6, 11 | none | equal | 1,040 | 1.4x |
| Corrupt Rogue (incl. Dark Stalker, Countess) | 16 / 256 | 10, 16 | none | equal | 1,240 | 1.2x |
| Skeleton | 16 / 224 | 12, **19** | 11, **19** | **d2d ends at 18** | 1,360 (d2d 1,320) | 1.1x |
| Skeleton Archer | 16 / 200 (bow) | 17, 21 | none | equal | 1,440 | 1.0x |
| Wraith | 18 / 256 | 12, 18 | none | equal | 1,320 | 1.1x |
| Arach | 11 / 240 | 8, 12 | 10, 16 | equal | 1,080 | 1.4x |

Cycle is an upper bound on the rate (every think attacks; the pace and aip rolls of the think layer only lengthen it), I. The 700 ms portal figure is below every row; it is an upper-bound design choice for the guard (knob text), not an error.

## Deviation list (d2d vs game.exe)

| id | game.exe | d2d | tag | differential |
|---|---|---|---|---|
| D1 | mode end = `max(2, ceil(frames x 256 / rate))` ticks after start (`0x553ac6..0x553ae7`) | `mode_until = (40 x 256 / speed) x frames x 100 / (100 + pct)` ms (`ai.cpp:346-348`): truncated frame ms, so one tick short when the speed does not divide 256 or the rate is modified; Normal: Skeleton A1/A2 18 vs 19 ticks | V run (game side, 1,632 cases) + V read (d2d), Python port of d2d | exists for the game side (`d48_cadence.py`); to make it a PR: a `test_action_tick`-style C++ run that prints d2d's mode-end tick per (record, rate) and compare with the TSV; oracle = the table row `g_end`. Effect: Skeleton swing cycle 33 vs 34 ticks (3 percent faster, I) |
| D2 | strike tick `ceil(256 x marker / rate)` | same (`frame_tick`) | V run vs port | `d48_cadence.py`, 0 of 3,072 differ |
| D3 | every marker 1..4 files an action | first nonzero marker only (`gamedata_load.cpp:1342`) | V read | no Act 1 class in the list has two attack markers; a differential would need the numeric-code records (U) |

## Bot findings (described, not changed)

| id | where | finding | tag |
|---|---|---|---|
| B1 | `internal/env/tuning_combat.go:127,161` `DangerHitMs` 1500 (`internal/combat/dangerwire.go:40` to `danger.go:163`) | one flat attack interval for every monster, "U: monstats has no attack frames"; the game's mode lengths are known (table above): Fallen 400 ms mode, about 1,000 ms cycle with the 15-tick think delay. The danger score underestimates the damage rate of the 41 percent Fallen share by about 1.5x at the same hit value | I (cycle), V run (mode) |
| B2 | `internal/env/tuning_bot.go:173,195` `PortalHitMs` 700 | below every family's mode-plus-delay (I); fine as an upper bound, but one value for all rows | I |
| B3 | `internal/combat/castguard.go:18-40` | `MonsterDps` takes `hitSec` from one knob; a per-class interval (data: mode frames, speed, aidel) would read `monstats` + AnimData; not wired | V read |
| B4 | n/a | the bot has no model of chill's effect on monster attack rate (chill slows the swing, Q7) | I |

## PR candidates

No PR candidate. D1 is proven only against a Python port of d2d's formula (V read of the C++), not against a built d2d harness; the rule needs the existing differential with mismatches before > 0 and 0 after. The fix location is clear (`ai.cpp:329-340`: take the `deadline(timing.frames)` path for every attack mode, not only Council and Mauler), and it needs a C++ test row for the Skeleton records before it is a candidate.

## Drill recipe (docs/forkdbg.md, docs/d2d-fork.md, docs/forkcheats.md); NOT run

- **S1 (D1, Skeleton):** `debug goto 2`, `debug spawn` a Skeleton at 3 cells; `step` 1 at a time with `monsters`; log the tick of each A1 start and of the return to NU. Game expectation: A1 held 19 ticks (strike at tick 12); the head shows 18. Repeat with a Fallen: 10 ticks both.
- **S2 (Q7, chill):** cast Frost Nova (or `debug` state 0xb) on a Fallen mid-swing and on one before it swings; swing length should be 10 ticks at -0, 20 ticks at -50 percent (V run table), unchanged for a swing already started.
- **S3 (D3):** none; needs the numeric-code records first.

## Matrix cells (proposed text)

- `act1-monster-fidelity-2026-12-04.md` row L7: "strike tick equal for every Act 1 class (0 of 3,072 cases, V run vs port); mode end one tick short in d2d for Skeleton at Normal and for rate-modified swings of other classes (D1)".
- MA09: "monster attack frame V run; mode end deviation D1 (Skeleton 18 vs 19 ticks)".
- Section 5 rank 2: closed except the C++ differential for D1.

## Files

`tools/emu/d48_cadence.py`: `UP=<scratch checkout of the fork tools with a built mpq-cat> tools/emu/ms_run.sh d48_cadence.py run > d48.tsv` (about 15 s at nice, 3,072 lines), `... sum d48.tsv`, `... table d48.tsv` (the family table). It needs the fork's `mode_rates.py` (upstream's older checkout lacks it).

## Missing glossary term (report)

"Mode end tick" (the tick a monster leaves an attack mode) and "strike tick" (the action event tick) are used here without a GLOSSARY entry.
