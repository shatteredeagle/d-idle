# Why the Sorceress retries Andariel every few game minutes on seed 6187 (card andyretry, TASK-75101)

Docs only. Read-only analysis of the lab run dir `night-2026-12-18-L` (arms GA6187, GB6187, GC6187 on tree guardone tip c42b5231b; controls `DMGSORC/level.fresh-andariel-sorc-b-3006` and `-3007` on tip 2e7fd71c3). No game, no writes there. Tags: V = read in a log, with file and grep; S = read in code, file:line; U = inference or unverified.

## Headline
1. The retry loop is not the bot's own retry rule. It is the stand-in player of the scenario runner (`cmd/d2scenario/tap.go`) tapping Start on Andariel again and again, plus the boss runner's three portal trips inside each start. The bot's own `autoRetry` (levels 1, max 3) only governs runs the board started itself, and none of these runs was (V: every `quest board: accepted sisters_to_the_slaughter/andariel` has a loopback `quests: action=start ... agent=go` line and a `tap start andariel` in the taps log; GB 15 accepts and 15 start taps).
2. A Start tap is never held by the act gate (S `docs/questboard.md:359`, `internal/bot/actgate.go:17`). So the hero is sent in at clvl 11 to 17 although the gate row for the Sorceress wants clvl 18 (S `internal/plandata/actgates.json:15`; V GB `act gate unmet ... gate_level: are 1 under the level 18` between nearly every attempt).
3. Each approach is a coin that almost never moves her life: the retreat line fires at the first contact (V: of 33 GB retreat decisions 21 are with Andariel at 95 percent or more, median 99; GC 35 of 47; GA 10 of 14) because the crowd line (45 percent) is read as soon as 5 adds stand within 12 and her first hits cost 55 to 60 percent of a 115 to 127 life hero (S `internal/boss/encounter.go:128-137`, `internal/boss/encounters.json:97-120`). Three trips per start (S `maxTrips 3`), then the quest parks, the tapper stops and re-taps after a level or 60 virtual minutes.
4. Nothing changes the odds between attempts: clvl stays 17 for about 600 game minutes in GB (V table below), belt healing stays at about 5 and the merc is alive in 38 to 42 percent of visits. The gate cannot be the fix at clvl 18 alone: 22 visits at clvl 18 across the three arms, 0 kills.

## How the data was read (commands)
Logs are plain (not zst) in the three arms (`out/*.bot.log`, 185 MB for GB) and zst in the DMGSORC controls. All reads were `nice -n 19 grep ... | head` or a small stdin filter, one stream at a time, nothing extracted.
- Attempts: `grep '"msg":"boss run"' bot.log | grep '"boss":"Andariel"'` (one record per boss run: phases, notes, elapsed, `cause`/`detail`).
- Retreats: `grep '"msg":"boss decision"'` (kind, reason `stage line N% (forced B), trip i/3`, `bossLife`, `heroLife`, `potions`).
- Hero state: the last `"msg":"minute"` line before each record (fields `age` = game minute, `clvl`, `maxLife`, `beltBoxes`, `deaths`, `goal`, `rstate`) and the last `merc: seen ... alive=` line.
- Gate: `grep 'act gate (met|unmet)'`; harness: `grep 'tap (start|stop) andariel\|re-armed' *.taps.log`.
Definitions: a "visit" is a run of boss-run records within 3 game minutes of each other (one portal-in with its outer-clear and retries); the table counts visits, the records are noted. "Gap" is game minutes between the starts of consecutive visits. Merc and belt are the last reading before the visit (the merc line is logged only when she is seen, so a visit with no fresh reading may carry a stale value: U for the exact count).

## Per-arm summary (V, derived from the greps above)
| arm | records | visits | start taps | kills | clvl of visits | merc seen alive | belt healing at visit | gap game min (median, range) |
|---|---|---|---|---|---|---|---|---|
| GA6187 | 18 | 12 | 18 | 0 | 17: 3, 18: 9 | 5 of 12 | 1 to 8 (median 5) | 39, 10 to 704 |
| GB6187 | 53 | 35 | 15 | 0 | 16: 5, 17: 22, 18: 8 | 14 of 35 | 0 to 9 (median 5) | 26, 4 to 68 |
| GC6187 | 60 | 39 | 18 | 0 | 14: 3, 15: 3, 16: 11, 17: 17, 18: 5 | 15 of 39 | 0 to 9 (median 5) | 27.5, 4 to 233 |
| ctrl 3006 | 11 | 7 | n/a | 1 (last) | 18: 6, 19: 1 | 0 of 7 ("no merc" in gate text) | 4 to 8 (median 6) | 27.5, 6 to 163 |
| ctrl 3007 | 2 | 1 | n/a | 1 (first) | 18: 1 | 1 of 1 | 6 | n/a |
Lab counts quoted in the brief (48 / 58 / 14 attempts) are boss-run plus board records; mine are 53 / 60 / 18 records, 35 / 39 / 12 visits. The brief's "best life 56 / 50 / 86 percent" does not match what the log says: the lowest Andariel `lifePct` in any `boss view: unique` line is 19 percent in GB (and `hold: no retreat: boss under 25%` decisions at 18 to 21 percent, hero at 15 to 36), 50 in GC and none under 76 in GA (V `grep -o '"lifePct":[0-9]*'` on Andariel lines). The 56 and 50 are the best of the sampled views, not the true minimum (U for why).

## Per attempt, by clvl bucket (V; merged runs of identical visits)
Hero life at the retreat is the `retreat i/3 at N% life` note.
| arm | clvl | max life | visits | belt healing / mana | merc alive | gap gm (med) | hero life at retreat | what the hero did in between |
|---|---|---|---|---|---|---|---|---|
| GA | 17 | 116 | 3 | 1 to 8 / 0 to 4 | 2 of 3 | 43 to 704 (373) | 37 to 43 | goal `reach_level`: clearing, traveling, resupplying |
| GA | 18 | 127 | 9 | 2 to 6 / 0 to 6 | 3 of 9 | 10 to 590 (28) | 39 to 44 | same |
| GB | 16 | 115 | 5 | 2 to 4 / 1 to 3 | 0 of 5 | 14 to 34 (27) | 25 to 41 | same |
| GB | 17 | 116 | 22 | 0 to 9 / 0 to 6 | 9 of 22 | 4 to 68 (22) | 15 to 44 | same |
| GB | 18 | 127 | 8 | 2 to 6 / 2 to 6 | 5 of 8 | 8 to 45 (36) | 36 to 44 | same |
| GC | 14 to 15 | 113 to 114 | 6 | 2 to 6 / 0 to 4 | 4 of 6 | 12 to 233 (26) | 18 to 44 | same |
| GC | 16 | 115 | 11 | 2 to 6 / 0 to 4 | 4 of 11 | 13 to 65 (37) | 37 to 43 | same |
| GC | 17 | 116 | 17 | 0 to 9 / 0 to 6 | 6 of 17 | 4 to 73 (24) | 1 to 55 | same |
| GC | 18 | 127 | 5 | 4 to 6 / 0 to 6 | 1 of 5 | 18 to 38 (22) | 22 to 44 | same |
| 3006 | 18 | 121 | 6 | 4 to 8 / 2 to 6 | none | 6 to 124 (16) | 35 to 38 | two long `idle` windows (120 and 119 gm) |
| 3006 | 19 | 132 | 1 | 6 / 3 | none | 158 | 43 (two retreats), then killed | `idle` 119 gm |
In-between activity (V, `minute` lines `goal`/`rstate` between visits): every gap in the three arms is `reach_level` with `clearing`, `traveling` and `resupplying` (a restock is part of nearly every gap, the belt is refilled to about 5 to 6), never straight back and never a merc revive that I could find (`merc: revive skipped (gold)` 123 times in GB after log line 380000, V). Gold at the visits is mostly 0 to 500, so the boss kit (`pullMinPotions` 6, S encounters.json) is often not full: the run notes read `potions 2 to 8 of 6`.

## Boss-kit state and stage/retreat lines (V)
- Kit: `restock visit: 4 antidotes of 4 (merc share 0 or 4), life 69 to 100%, potions 2 to 8 of 6` on roughly half of the records, the others skip the restock (`staging portal skipped (stager true, portal false)` or `(one cast left)`: no town portal scroll left). `abort ... potions 0 < need 3`: GB 1, GC 2. `escape: hasTP true noTP false`: GB 2 (hero at 20 and 6 percent).
- Retreat: GA 14 decisions (trip 1/3: 11, 2/3: 2, 3/3: 1), GB 33 (25, 6, 2), GC 47 (33, 12, 2). Hero life at the decision median 39 to 42 (min 1 to 15), boss median 99 to 100. The log line is `combat staged: retreat line crossed, back to the boss runner` (GB line 385411) followed by `boss decision ... stage line 45% (forced true)` (385420): "forced" is the fighter yielding on the line (S `internal/boss/encounter.go:610-612`).
- Records end `class behaviour, cause misfire, detail retreat` (GA 16 of 18, GB 45 of 53, GC 47 of 60) or `cause harness` (7 and 7 and 1), that is the retreat portal or the harness cancelling a long run; after two such ends the board parks `died_too_often` (GB 18:26, 18:36, 18:38, 18:46, 18:57, 18:59, 19:10) or `gave_up` (GB 19:02, 18:43).
- The one cast guard line is `boss run ... cause misfire detail cast` (GB 1, GC 2): the three guard modes are alike here (V counts above).

## What drives the loop (V and S)
1. Start taps. `cmd/d2scenario/tap.go:343-345` stops a parked chunk and `:395-420` taps the button the row shows (a `risky` word still has a Start button). The first Andariel accept in GB is at clvl 11 (taps log line 82, 17:25:18; `quest board: parked ... too weak for Go to Catacombs level 4` five seconds later), then again at clvl 12, 13, 14 and so on.
2. After a park the tapper skips the chunk 600 tapper seconds (`tapParkSkipS`, `tap.go:85`), counts 8 stops (`tapRetryMax`, `:55`) and re-arms the budget when the hero levels up OR 3600 virtual seconds pass (`rearm`, `:206-237`; log `stop budget ... re-armed (3614 s waited; 16 of 40 stops used overall)` in GA and GC), up to 40 stops per chunk (`tapStopHardMax`, `:78`). A time re-arm needs no level or kit change, which is exactly the loop at clvl 17.
3. Inside one start, the boss runner makes three portal round trips (`maxTrips 3`, `retreatPct 40`, `crowdRetreatPct 45`, `restockVisit true`, `pullMinPotions 6`: `encounters.json:97-120`), each one a `boss run` record that ends with the retreat. After three trips the line is left to the script (S `encounter.go:600-602`), the only place a kill happened (3006).
4. The bot's own rules do not see it: `retryWhy` (S `internal/questboard/auto.go:554-571`) requires +1 level, a filled body slot or a living merc between attempts and caps at 3, but only for board-started runs (`autoRetryTick`, `:575-599`, `q.AutoStart == "ready"` and the park is the board's own). A park of a player-started run is "the player's to clear" (S the same comment).

## Comparison with the 3006 and 3007 kills
| | 3007 (kill) | 3006 (kill) | 6187 arms (no kill) |
|---|---|---|---|
| clvl at the kill / attempts | 18 (max life 121) | 19 (132), after six visits at 18 | 16 to 18 (115 to 127) |
| merc | alive, level 15 (V `merc: seen alive=true`) | none | alive in 38 to 42 percent of visits, never decisive |
| belt at the kill | healing 0 (after the restock trip), mana 4 | healing 6, mana 3 | 5 median |
| retreats before the kill | 2 (boss 100, then 32 percent) | 2 (boss 87 and 87) | up to 3, boss mostly 95 to 100 |
| how it ended | she was dead on the next entry (`outer-clear,stage,pull-hold,locate,loot`, 27 s); the merc was fighting while the hero was at the portal (U, no `boss killed` line) | third approach after two retreats, `attack,hazard:adds,...,attack,loot`, 3m26s | never |
| tree tip | 2e7fd71c3 | 2e7fd71c3 | c42b5231b (guardone: cast guard modes, nothing in the boss row) |
- What differed and what did not: clvl 18 and a living merc (3007) and clvl 19 (3006) are the only differences I can read; the belt and the retreat pattern are the same as in the failing arms (V). The 6187 arms also reach clvl 18 with a merc (GB 5 of 8 visits, GA 3 of 9) and still do not kill (0 of 22). So 2 kills in 8 visits (the two controls) against 0 in 86 (6187) is more than the level and the merc explain; the seed (the arena geometry or the add pack, U) or the guard tip (U, c42b5231b is two commits above 2e7fd71c3 plus board merges) are not ruled out. Needs the same seed on the control tip: not run here.
- The 3006 kill follows a 158 game-minute `idle` window (`goal ""`, `rstate idle`) that raised clvl 18 to 19; the failing arms have no idle window, they go straight back to leveling and tap again within 22 to 37 game minutes (median), and at clvl 17 GB needed about 600 game minutes (gm 1201 to 1799) for the next level.

## Recommendation
A gate on retrying is the right fix, in the harness first and in the board second; no change to the retreat numbers.
1. The stand-in player must not re-tap an Andariel chunk it just stopped until the hero state changed: at least +1 clvl (the same rule as `autoRetry.levels 1`), or a filled body slot, or a living merc since the last attempt, and NOT a bare 3600 s re-arm. Owning code: `cmd/d2scenario/tap.go:206-237` (`rearm`: drop the `tapRearmEveryS` case for boss chunks, or require `lvl > spentLvl`) and the start branch `:395-420`. This is the lab lane's file, not the bot lane's. Effect on 6187 (U, not simulated): fewer starts at the same clvl; GB spent 22 visits at clvl 17 over about 600 game minutes.
2. Make the tapper honour the act gate for boss chunks (the real player may override, the scripted one should not): do not tap Start while the board reads `gate_level` unmet, i.e. clvl 18 for the Sorceress, until the harness's own stop budget is spent. This would have held every GB start before the first `act gate met` at 19:16 wall time (clvl 18).
3. Since clvl 18 still fails (0 of 22 here), do not raise `retreatPct`/`crowdRetreatPct` and do not drop `maxTrips`; first measure why a visit costs 55 to 60 percent life with Andariel still at 100 (needs a fight-level log of damage dealt per approach: the boss view line has `lifePct` only; I could not read damage dealt from the logs). Candidate bot-side change for a later card: let the Sorceress row fight through the first crowd contact (crowd line only after the boss was hit, `NoRetreatBossPct` style) or raise the gate to 19 or 20 (U: 3006's only kill is at 19, one sample).

Proposed card text (not created):
- Card A (lab lane, `cmd/d2scenario/tap.go`): "tapboss: a stopped boss chunk is re-tapped only after a level gain, a filled body slot or a living merc; no time re-arm for boss chunks; no Start tap while the act gate is unmet (campaign tapper only). Acceptance: a unit test on `rearm` and a scenario log of GB-like data showing Start taps at gate-met levels only; evidence: a night run on seed 6187 with `taps.log` lines `re-armed (level up ...)` only."
- Card B (bot lane, `internal/questboard/auto.go:554`, `data/questboard/act1.json:484`): "autoRetry for player-started boss runs: after `autoRetry.max` failed tries the chunk reads `risky` with the reason `boss_failed` and its Start button asks for confirm, same words as the bot-started rule (docs/questboard.md 'never holds a tap' stays for the first tries). Needs the owner's decision first (changes the 'tap is never held' rule)."
- Card C (bot lane, research): "andy6187-damage: log damage dealt and Andariel life per approach, replay seed 6187 on tip 2e7fd71c3 and c42b5231b, answer whether the guard tip or the seed explains 0 of 86 against 2 of 8."

## Dead ends and open questions
- Brief's "best life 56 / 50 / 86" vs the log minimum (19 / 50 / 76): not reconciled (U, the lab figure may be from another counter).
- Merc readings are sparse; my 38 to 42 percent is a last-seen figure, the lab says 28 to 34 (U which is right).
- I did not find a `boss kit` log line by that name in the run; kit state above is from the `restock visit` note, the `potions N of 6` note and `invariant field-entry-no-kit` (V, GB 185 lines by `grep -c`) (S `internal/bot/actgate.go:236-239`, `routeguard.go:618-671` for `andarielKitFrom`).
- `docs/probes/earned-andariel-f6140-2026-12-18.md` is a Paladin kill on a different pin; not comparable for the Sorceress.
