# Real-time pacing of d.idle: real hours per class at 1x (card pacing, 2026-12-04)

> status: current, docs and measurement only, nothing changed in code or data. Tags: V = read this run (source named), S = derived from V numbers or a cited source, U = unverified. Verified: offline (lab bot logs, two real-time soaks on the Mac minis read read-only, the Linux and Windows soak docs); no live game was started. Seeds: one per class, so every hour figure has a band, not a point.

## 0. Answer
1. A game minute in the bot's `minute` line is one wall minute at 1x: the line is written when `Clock.Now()` has advanced a minute (V, `internal/bot/observe.go` `minuteLine`, `o.lastMinute`), the lockstep clock is 40 ms per tick (V, `docs/d2d-tick-rate.md` as cited by the earnedandy probe), and the shipping soak on the Paladin Mac mini logged 183 minute lines in 3.04 h (60, 60, 60, 3 per wall hour, V) and the Sorceress Mac mini 134 lines in 2.30 h (V). So game minutes / 60 = real hours at 1x.
2. Acceleration does not inflate progress much, but the real-time heroes are slower than the lab ones: at the same game minute the real-time Paladin is at 0.8x of the lab XP and the real-time Sorceress at 1.0x to 0.7x (section 2, V, one seed each). Level-time ratios real / lab: 1.2 to 1.5 on the Macs, about 1.9 on the Windows PC and about 2.7 on the nice-19 Linux host (V). I use 1.4 as the expected factor and 2.0 as the pessimistic one (S).
3. Real hours from a fresh hero, expected (lab minutes x 1.4): Paladin clvl 10 in 3.4 h, clvl 15 (its Andariel gate) in 9 h; Sorceress clvl 10 in 4 h, clvl 18 (provisional gate) in 22 h with the default attack table and leveler (S). At 1x with no help that is 9 h and 22 h for the first boss, or 1 and 2 days of a machine left on; the lab-only floor (factor 1.0) is 6.5 h and 16 h.
4. The earned bot does not reach Andariel by itself: the board holds the boss back on `gate_torso` (no body armour is ever equipped, auto-equip is a later unlock), the Paladin plateaued at clvl 17 to 20 in three earned runs of about 760 to 1,190 game minutes and never entered Catacombs 4; the only Andariel kill without a tap was the Sorceress leveler's accidental one at game minute 1,408 (clvl 18) (V, probe docs). "To Andariel" below therefore means "to the gate level"; the kill itself is a short fight on top.
5. Top levers (S, hours at 1x, expected factor): leveler field fix 8 to 12 h for the Sorceress, Fire Ball default table about 6 to 9 h (lower gate, section 5), quest-first ordering and the merc 1 to 3 h each; the Paladin has little left to save except removing the torso hold.

## 1. What a "game minute" is and the conversion (V)
- `minuteLine` is called when `now.Sub(o.lastMinute) >= time.Minute` with `now = r.e.Clock.Now()` (V, `observe.go` lines 527 to 540). In a lockstep lab run the clock is the virtual clock (1,500 ticks of 40 ms = 60 s of game time; the earnedandy probe states "one line per 1500 ticks"); in the shipped bundle it is wall time and the game runs at 25 ticks per second.
- Check against real-time logs (V): Paladin Mac mini (shipping bundle 0.1.4, since 10:15 EST): 183 lines in 3.04 h; Sorceress Mac mini (since 10:59 EST): 134 lines in 2.30 h; per-hour counts 60 / 60 / 60 and 60 / 56 / 18 (the last hour partial). No minute is lost to a relaunch: the Paladin Mac mini logged 39 `relaunch` lines in 3 h (21 chicken, 8 leave, 6 savepoint, 4 newgame, 21 "unreachable" markers), each re-entering the game within 1 to 2 s of the log line (V, d2bot.log timestamps, e.g. 10:29:14.96 leave, 10:29:16.34 re-entered). Restart and save overhead is therefore not a pace cost; the cost is the idle fraction and deaths of the hero itself.
- Idle minutes (minutes with no XP gain, V): lab Paladin 22 %, lab Sorceress 12 %, Mac Paladin 11 %, Mac Sorceress 9 % of minute lines. So acceleration does not hide dead time either; the real runs have less.

## 2. Real-time against lab at the same game minute (V, minute lines)
| run | where | xp at minute 60 / 90 / 120 / 150 / 180 | clvl at minute 180 |
|---|---|---|---|
| Paladin lab (`earnedandy`, seed 13, 15.6x lockstep) | worker host | 22.7k / 39.4k / 52.2k / 59.7k / 71.7k | 10 |
| Paladin real time (Mac mini, 0.1.4 bundle) | M4 mini | 13.6k / 27.1k / 37.6k / 46.0k / 54.7k | 9 |
| Sorceress lab (`sorcheld/out-clone`, seed 7) | worker host | 15.7k / 20.6k / 27.5k / 43.4k / 64.7k | 10 |
| Sorceress real time (Mac mini, 0.1.4 bundle) | M1 mini | 10.9k / 15.6k / 26.5k / - / - | 7 at 2.3 h |

Level times, minutes from the start (V): Paladin real c5 at 27, c6 61, c7 81, c8 104, c9 143 (lab c5 25, c9 97); Sorceress real c5 52, c6 91, c7 116 (lab c5 38, c6 56, c7 96). Windows PC Sorceress soak (V, `bundle-windows-soak-0.1.4`): c5 51, c6 91, c7 131, c8 191, c9 281 (lab Sorceress c9 151). Linux soak (V, `bundle-linux-soak-0.1.4`): clvl 10 and 66.4k XP after 8 h 3 min, where the lab Sorceress was at 64.7k after 180 minutes: 2.7x. Both soaks ran at BelowNormal or nice 19 on shared hosts and were process soaks, not pace measurements (U whether the game ran below 25 ticks per second there; I did not find a tick-rate sample).
Reading: lab XP per game minute is about 1.0 to 1.4x the Mac real-time rate in the first 3 h (V, section above), so an accelerated number overstates real pace by 20 to 50 percent on a dedicated machine and by about 2x on a loaded one. Cause not found (U): candidates are the lockstep bot acting with zero latency, one seed against another, and the 0.1.4 bot differing from the lab commit.

## 3. Table: game minutes to real hours (lab curves, V from minute lines; hours S)
Minute at the first line of the level; hours = minutes / 60 x factor (1.0 = lab floor at exactly 1x, 1.4 expected, 2.0 pessimistic).

| to clvl | Paladin min | Pal h 1.0 / 1.4 / 2.0 | Sorceress min | Sorc h 1.0 / 1.4 / 2.0 |
|---|---|---|---|---|
| 5 | 25 | 0.4 / 0.6 / 0.8 | 38 | 0.6 / 0.9 / 1.3 |
| 9 | 97 | 1.6 / 2.3 / 3.2 | 151 | 2.5 / 3.5 / 5.0 |
| 10 | 144 | 2.4 / 3.4 / 4.8 | 169 | 2.8 / 3.9 / 5.6 |
| 14 | 346 | 5.8 / 8.1 / 11.5 | 323 | 5.4 / 7.5 / 10.8 |
| 15 (old Paladin gate) | 390 | 6.5 / 9.1 / 13.0 | 404 | 6.7 / 9.4 / 13.5 |
| 16 | 445 | 7.4 / 10.4 / 14.8 | 551 | 9.2 / 12.9 / 18.4 |
| 18 (Sorceress gate, provisional) | 569 | 9.5 / 13.3 / 19.0 | 960 | 16.0 / 22.4 / 32.0 |
| 20 | 863 | 14.4 / 20.1 / 28.8 | 1,914 | 31.9 / 44.7 / 63.8 |
| 21 (old Sorceress gate) | about 1,213 (S) | 20.2 / 28.3 / 40.4 | about 2,782 (V clone + clone2) | 46.4 / 64.9 / 92.7 |

Sources (V): `earnedandy/out-loadout.earnedandy-fresh` (Paladin seed 13, 1,129 minute lines, 16 restarts, 1 death), `sorcheld/out-clone` and `out-clone2` (Sorceress seed 7, 2,111 plus 1,493 lines), lab dir on the worker host. They agree with the clvl-14-to-N counts of `act1-leveling-curve-2026-12-04.md` (Paladin 44 / 99 / 223 / 517, Sorceress 81 / 228 / 637 / 1,591). That doc's section 5 is not a source for gates (its banner); the gate levels here are the provisional 15 / 14 (Paladin, with the retreat on) and 18 (Sorceress, Fire Ball table).
Quest splits at 1x (V, earned Paladin runs): Den of Evil at game minute 37 to 51 (clvl 5), Blood Raven at 78 to 185 (clvl 8 to 11), i.e. 0.6 to 0.9 h and 1.3 to 3 h; Cain, Smith, Countess never start (the `scroll` chunk stays `ready`, V in two earned runs).

## 4. Norms and what a player sees
- Human D2 (S, thin sources): Normal Andariel is level 12 and players report killing her around clvl 8 to 12 on a first run (a forum thread, [GameFAQs, "Lowest level you were when you beat an act boss"](https://gamefaqs.gamespot.com/boards/370600-diablo-ii-lord-of-destruction/46308345), and the monster facts on [Icy Veins](https://www.icy-veins.com/d2/andariel-run-farming-guide)). I found no sourced "hours to Act 1 boss"; 1 to 3 h of active play for clvl 9 to 14 is the common estimate (U, not cited). `internal/plandata/boss_levels.go` already says a human kills her at clvl 9 to 10 (V, user recalibration 2026-11-24). Reddit was not read.
- d.idle against that: the Paladin reaches clvl 9 in 2.3 h and 14 in 8 h (expected), so the bot is 3 to 8 times slower than a human to the same level and has no skill at the boss; that is the price of an unattended hero (S).
- Idle-game norms (S, general knowledge, no source cited here): the first session pays a visible milestone within 5 to 15 minutes, the first "boss" or unlock within the first day, and away progress is paid at a fraction (often 50 to 100 percent) of the online rate. d.idle has no offline reduction: it plays at 1x only while the machine and the game run (V by design, no offline simulation exists; U for a planned one).
- What the owner sees at 1x, expected factor 1.4 (lab minute = real minute / 1.4), start 09:00 (S from the V curves): Paladin: 09:30 clvl 5 and the Den chunk done or running; lunch (12:00, 3 h) clvl 9; evening (18:00, 9 h) clvl 14 to 15 and the gate met, but the board then stalls on `gate_torso` and the Cain hand-in (V, earned runs), so nothing new happens until the player equips armour or taps the next quest; next morning (24 h) clvl 19 to 20, farming Catacombs 1 to 3. Sorceress: 09:30 clvl 4; 12:00 clvl 8 to 9; 18:00 clvl 14; next morning (24 h) clvl 18, the provisional gate (the Sorceress curve is flat from clvl 15 with the default leveler: 14 to 18 takes 13 h expected). First 15 minutes (V, Mac logs): Paladin clvl 3 at 9 min, clvl 4 at 16; Sorceress clvl 3 at 7, clvl 4 at 27.
- Compared with the idle norm, the first 3 h are fine (a level every 10 to 25 minutes to clvl 8 for both classes); the stretch from clvl 14 on is the problem for the Sorceress: 14 to 18 is 637 game minutes (11 to 15 h) and 18 to 20 another 950 (V); a level then takes hours, which in an idle game reads as broken, not slow (S).

## 5. Levers, ranked, with estimated real hours saved (S; expected factor 1.4 unless noted)
Estimates reuse the V curves; none was run at 1x.
| rank | lever | applies | hours saved to the gate | basis and risk |
|---|---|---|---|---|
| 1 | Leveler field fix (Catacombs 2 and 3 instead of Burial Grounds, Stony Field, Black Marsh, Dark Wood, Cold Plains from clvl 15) | Sorceress mainly | 8 to 12 h of 22 h at gate 18 (about 340 against 637 game minutes from clvl 14, `act1-leveling-curve` 3.3); Paladin little | the fix is on main per the brief; not re-measured here (U); needs the fields safe |
| 2 | Fire Ball default table | Sorceress | lowers the sensible gate from 21 to 18: saves about 43 h at 1x against gate 21 (clvl 18 at 22 h expected against 65 h) and about 22 h against gate 20 (45 h); it is the only lever that moves the kill rate | arena evidence only (CHEATED kit, direction only per the testing review); default on main per the brief, not re-verified |
| 3 | Quest-first ordering (Den, Blood Raven, Cain, Smith rewards: Den at minute 37 to 51, Blood Raven 78 to 185) | both | 1 to 3 h to clvl 14 (quest XP and gear arrive 3 to 8 hours earlier: the quest rewards plus the Den charms are free levels); Cain and Smith never start today | U for the XP value of each reward; needs the Cain `scroll` chunk fixed first |
| 4 | Merc earlier (one gate level off) | both | 1 to 2 h at clvl 14 to 15 for the Paladin; 3 to 6 h for the Sorceress at clvl 17 to 18 | `levelMerc` card; gold purse needed (S) |
| 5 | No restarts while safe (adaptive save knob, dark) | both | under 0.5 h: relaunches cost 1 to 2 s each (V, section 1), so the knob saves safety, not pace | do not expect pace from it |
| 6 | Lower gate level (Paladin 14 alone, Sorceress 17) | both | 0.7 to 1.3 h per level for the Paladin at clvl 14 to 16, 3 to 6 h per level for the Sorceress at 16 to 18 | the gates are provisional; each level lowers the 8-of-10 kill rate (U) |
| 7 | Act skipping (go Act 2 with a lower clvl or via a tap) | both | the whole Act 1 grind past clvl 18 (4 to 6 times the XP per kill at clvl 20 in Act 2, `act1-leveling-curve` section 4) | needs a survivability run in Act 2, unmeasured (U); against the progression design "solid per act" |

What not to do: cheating or writing XP or level (the crutch rule: a measured run with a gameplay write is CHEATED and counts for nothing; a shipped XP boost hides the fault instead of fixing the field choice and the idle minutes); shortening the path by SETUP-written gear into the "earned" claims; and tuning from one seed or from the lab speed (section 2: the lab overstates real pace by 20 to 50 percent).
Design note (S, owner decisions in `docs/decisions.md`: pacing gates are a price never a wall, friction-free is earned): a stall at the gate is acceptable as design, but hours of pure grind past clvl 17 for the Sorceress are not an unlock; that wall is the field choice, not the rule.

## 6. Limits
- One seed per class in the lab; one hero per Mac mini, both still running and read read-only (no tokens or other fields copied; only the `minute` and level lines were read). Their trajectories are partial: Paladin clvl 9 at 3.04 h, Sorceress clvl 7 at 2.30 h; the table after clvl 10 rests on lab curves times a factor measured only to clvl 7 to 10 (U for later levels: the factor could grow or shrink with the kill-rate mix).
- The Linux and Windows real-time soaks ran on loaded, niced hosts and are process soaks; I used them for the upper factor only.
- The cause of the 1.2 to 1.5x real/lab gap is not isolated (section 2, U). A 1x twin run per class on the shipping engine is required by the owner's clock rule (variable-control section 2.5); this doc's Mac data are not that run (hero, seed and commit not controlled).
- Human hours to the Act 1 boss are not sourced (section 4); the idle-game norms are general (S).

## 7. Controls (docs/process/variable-control.md checklist, read-only measurement)
Claim: "game minutes equal wall minutes at 1x and the real-time hero progresses at 0.7 to 1.0 of the lab XP rate over the first 3 h" (V on two heroes; label: uncheated bundle runs, not a gate). Measured event: minute lines count and clvl at minute. Hero entry: fresh Paladin and Sorceress, bundle 0.1.4, `campaign:normal_act1`, no cheats. Seeds: one per run, not independent n. Code and engine: lab bot at the earnedandy / sorcheld commits against the 0.1.4 bundle (not equal, named). Clock and host: lab 15.6x lockstep at nice 19, Mac minis at 1x, no other load known. Judge: none (observation). Can fail: not applicable (no assert). Decision rule: none; recommendations only.

## Update 2026-12-05: the Paladin gate moved from 15 to 18

Owner decision (card palgatefix): the Paladin Andariel gate is clvl 18 with or without a merc, not 15/14. With the table above (lab minutes x factor) the gate costs 569 lab minutes instead of 390: 9.5 h at factor 1.0, 13.3 h at 1.4, 19.0 h at 2.0, against 6.5 / 9.1 / 13.0 h before, so about 3 h more at 1.0, 4 h at 1.4 and 6 h at 2.0 (S, from the curve in `act1-leveling-curve-2026-12-04.md`; U for the real-time factor past clvl 10). The statements above that name 15 or 14 as the Paladin gate describe the earlier row. The "Paladin" line in the expected-day list shifts the gate moment from the evening (9 h) to about 13 h, so the next morning rather than the first evening.
