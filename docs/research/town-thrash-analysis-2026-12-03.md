# Town-thrash, action-failed and field-entry-no-kit: analysis (2026-12-03)

> status: current. Card `thrashlog`. Source: accelerated lab logs (the soak logs are gone); question raised by docs/probes/bundle-linux-soak-0.1.4-2026-12-03.md (206 `invariant town-thrash`, 80 `field-entry-no-kit`, 167 `action failed` over 8 h).

## Evidence and its limits
13 bot logs of Proving Ground / earned / staged Paladin runs on the worker host (earnedandy out*, andysetup out*, andyfix out*, andyfix2 out*, pallheld out). Only one is a fresh start from clvl 1: `earnedandy-fresh` (72 min wall, clvl 1 to 20, 328k lines, 1129 `minute` lines, so about 16x game time: V, minute lines versus wall time). The other twelve are staged clvl-18 runs and carry no thrash or no-kit lines. All claims below are Paladin, Normal, act 1 (U for other builds). The invariant clock is the engine clock (`r.e.Clock`, invariants.go:493), so "an hour" is game time (V, code).

## 1. town-thrash
| clvl band | town trips | game minutes | trips per game hour |
|---|---|---|---|
| 1-5 | 10 | 44 | 13.6 |
| 6-10 | 33 | 136 | 14.6 |
| 11-15 | 59 | 264 | 13.4 |
| 16-20 | 119 | 685 | 10.4 |

(V: `state ... to resupplying` lines, `minute` lines per clvl.) Threshold is 17 per hour, so the run sits just under it and crosses it in bursts: 90 lines in 2 episodes (14:37 to 14:40 and 14:59 to 15:11 wall). A line is the condition, not an event: the row has the default 60 s gap, so 206 lines in 8 h is at most about 3.4 h above the threshold (V, invariants.go:416). The soak count is therefore "hours above 17 trips/h", not 206 incidents.

Trip causes in the fresh run (221 trips): emergency town portal 47, kit below 4 (3/4 or 2/4 hp, belt columns under 50%) about 34, heal below resume line 19, route guard "Leaving a guarded area (N healing potions < 3)" 27, area done 12, pack full about 18, merc revive (gold 9k to 40k) about 22, rest chores and quests. So about 60 percent are potion driven.

Traced example (V, 15:01:15 to 15:01:49 wall): clvl 15, life 215, belt of 8 Minor Healing Potions. Shop stock reads `Minor Healing Potion/30` only (maxHPTier 4), 150 to 280 gold per visit with 3000 gold in hand. The hero walks Catacombs 1 to 3 and drinks 6 potions in 1.3 s of fights, then chickens; town, buy 5, walk back, drink 6 again, route guard "2 healing potions < 3" sends it home. Each cycle is about 20 s wall (about 5 game minutes). A Minor potion heals about 45 of 215 life, so it is spent faster than it heals (potion strength S, vanilla Minor 45).

## 2. field-entry-no-kit
Nine distinct events in the fresh run (the other nine lines are the `minute` echo), every one `missing=healing potions 1/4 or 2/4`, gold 2.2k to 38k, so NOT gold limited (V). Areas 9, 4, 34, 36, 34, 6, 2, 33, 6: mostly deep areas, never the first field next to town. In the traced event the town visit ended with `beltHP 8` (shop visit line 15:01:42), the hero walked Catacombs 1 and 2 and the invariant fired at 15:01:46 in area 34 with 2 potions left: the kit is read on the first invariant tick after the departure (invariants.go:513, "once per departure"), and that tick comes late because the loop is inside a travel action while the potions are drunk. Verdict: observer artefact, not a restock bug (V for this event, S for the other eight by their areas).

## 3. action failed
All 13 logs, 523 lines (streak counter `consecutive` is capped at 5 = MaxStepFailures, then `escalate`):
| what | err (shortened) | n |
|---|---|---|
| travel to X | exit to Inner Cloister: nav: no exit to that level (nothing new since the last search) | 261+35 |
| travel to X | exit to Barracks: same | 97+23 |
| travel to X | exit to Inner Cloister: nav: timeout: leaving for level N | 33 |
| travel to X | exit to Barracks: no path: closest reachable point | 11 |
| travel to X | level changed during the walk (Outer Cloister, Jail) | 12 |
| travel to X | no path: already there: empty path | 9 |
| back to field | portal led to another level / called outside town | 14 |
| travel | gate on the map but not reachable (cut_off) | 5 |
| quest hand-in / board step | item did not change, dialog missed, dead | about 6 |

Streak histogram (consecutive 1..5): 136, 104, 96, 94, 93: the streaks run to the cap, i.e. 93 escalations; the failure is retried, not recovered. In the fresh run: 52 lines, same shape. Almost all are nav: the "travel to X" target (Dark Wood, Stony Field, Tower Cellar, Catacombs 3, Jail) is routed through Inner Cloister or Barracks and the exit search finds nothing new. These look like one nav defect (a level-graph route that goes the wrong way through the cloister/barracks chain, or an exit not discovered), already visible in the staged runs, so it is not a low-level economy effect. Cause U (needs the nav owner and a trace of one streak).

## Verdict
1. field-entry-no-kit: instrument artefact. Fix the sampling, not the bot.
2. town-thrash: real, but of limited size (10 to 15 trips/h, threshold 17). Cause is potion economy, not gold: the shop offers only Minor potions while the hero fights at clvl 15 in Catacombs, so a belt lasts seconds. Whether a player would do the same: a player at clvl 15 buys Light/Greater potions or Rejuvenation and does not tour Catacombs 3 with minors; stock tier at clvl 15 in the real game is U (the lab shop may not model the stock refresh). Not intended behaviour, but not a one-line bug.
3. action failed: a real nav bug family (travel exit not found, 93 escalations), independent of level or gold.

## Proposed fix cards (not implemented)
- thrash-sample: take the kit snapshot on the departure edge (last in-town snapshot or the first field tick of the exit step) and log `trips=` and the cause list with `town-thrash`; give town-thrash `GapSec: 600`. Test: mem.Fake belt drained after departure must not hit no-kit. Owns internal/bot/invariants*.go.
- potion-tier: check live whether Akara stocks Light/Healing at clvl 10+ (the log says Minor/30 only, `maxHPTier 4`); if the stock is wrong, fix the shop reader; if right, make the route guard refuse Catacombs with fewer than the kit's potions or at a potion strength below the area's damage (data in the plan table, per build). Live check: one town visit at clvl 15 reading the shop panel.
- nav-exit-streak: trace one `exit to Inner Cloister ... no exit` streak (journal of the fresh run, 14:5x to 15:0x) and fix the route or the exit discovery; make `travel` give the area a cool-down instead of five identical retries.
