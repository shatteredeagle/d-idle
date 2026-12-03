# Per-act segment metrics for Proving Ground runs (card actmetrics, 2026-12-02)

> status: tool and assert merged with the card; numbers below are from the finished Paladin quests proof ([paladin-quests-proof-2026-12-02.md](paladin-quests-proof-2026-12-02.md)). Tags: V = read from the run files on the worker host, U = unverified.

User direction 2026-12-02: judge the bot per act, later define "solid" empirically. The headline pass condition of a long row is the act boss killed inside the time cap; the cap is the row's `budget.virtual_min` (virtual minutes, lockstep clock), shown in every report as `budget_min`.

## Tool

`d2scenario acts [-json] results.json [bot.log]` reads a finished run and prints one row per act segment (consecutive minutes in one act; the act comes from the level id of each `minute` line, `data.ActOfArea`). The bot log defaults to `<id>_<class>_<seed>.bot.log` beside `results.json`. Columns: entry and exit minute, clvl in>out, hero deaths, merc deaths (`merc: died` lines), potions bought (`shop: bought` potion lines, one each, U: quantity per line) and used (`potionsUsed`), kills, gold in>out (carried plus stash, U: gold fields look odd at the end of seed 12 and 13), act boss and the minute it died, end reason. Then one summary line.

End reason: `boss_killed` (the act boss has a `combat kill` line), `act_change` (left for the next act without it), `time_cap` (last minute >= 98 % of the budget), `stalled` (clvl and kills unchanged for 30 minutes at the end), `run_ended` (log stops early, still progressing).

## Assert

`{"kind":"boss_killed","code":"andariel"}` (optional `from_min`, `to_min`): passes when the bot log has a `combat kill` line with `monster=Andariel` (case-insensitive). It is a `log_line` in disguise, so it uses the same linear virtual-minute mapping for its window (U). The boss flag of the kill line is not required (U whether d2d sets it for Andariel). The row `loadout.paladin-act1-andariel` (agent palandy) was not touched; it can switch to this kind.

## Check on real logs (V)

Run on the three palproof3 seeds (min 1200 budget): 1 segment each (act 1 only), clvl 1>20 / 1>17 / 1>20, hero deaths 1 / 1 / 1, merc deaths 28 / 22 / 19, kills 9651 / 10710 / 11310, no boss, end `time_cap`. Hero deaths, merc deaths and final clvl equal the proof doc's table. Not run on a log with an act change or a boss kill (none exists yet); those paths are covered by synthetic fixtures for a Paladin-like and a Sorceress-like run (`internal/scenario/actseg_test.go`, U for real logs).
