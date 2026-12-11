# Neo Barbarian "stalled after Den of Evil at clvl 5" (0.1.6 rc)

Author: coordinator research agent (docs only). Read from tag `didle-v0.1.6` (commit 1767faa24). Tags: V = read in a file at that tag, U = not verified live. No game, no log from the Neo was available: everything below is from code and data, and the causes are ranked, not proven.

## 1. What a fresh hero is supposed to do after the Den hand-in

- Den of Evil is `autoStart: allowed` (V `data/questboard/act1.json`). In the packaged app nothing is opted in: `quests.autoAll` is not in the app preset and `release/features.json` row `auto-quests` makes it an unlock (V; ADR 0036 items 2 and 5). So the player's Start tap starts every quest, the Den included.
- After the hand-in the board has no accepted chunk. It does not idle: the default mode is `train` (V `docs/questboard.md`: "Between chunks the hero trains: one `task.StepLevel(clvl+1)` slice per tick"). Training follows the class level plan: Barbarian (melee row set, `internal/plandata/levelplan-normal.json`, `active:false` = review-only table, U which runtime path reads it) goes Blood Moor to clvl 4, Cold Plains clvl 4 to 8, the Den once, caves 6 to 9, Stony Field from 7.
- Next offer: Sisters' Burial Grounds (Blood Raven), `autoStart: allowed`, risk `boss`, `legacyFloor` melee 7 (caster 8, summoner 9) (V). Under the floor the readiness word is `risky`, and `too_hard` only when `LegacyWall` is set and the hero is that many levels under (V `internal/questboard/readiness.go:197-208`, the Paladin clvl 4 comment). Blood Raven is therefore not "ready" at clvl 5; it is a tap only from about clvl 7 (or earlier by the margin model if it says safe).
- The meter line (V `internal/questboard/mode.go:75-83`): clvl 5 gives "Training toward Sisters' Burial Grounds: 2 levels to go."; at 7 "Training. Sisters' Burial Grounds is ready; tap Start when you want it."; "level is not the gap, the margin still says too hard (gear, potions or resistances)" when the level is met but readiness says too hard.
- Search for Cain is `never` (hazard, floor 11); the rest of Act 1 is `allowed` with floors 11 to 16.

## 2. Ranked stall causes

### (1) Normal training that looks like a stall, or a missed Start tap (most likely)
The hero is leveling in Blood Moor/Cold Plains with "2 levels to go". No quest is startable, so there is no button. On a slow Barbarian (Bash, no merc) clvl 5 to 7 takes a while and the owner sees the hero standing, walking back to town for chores, or killing slowly.
- Screen: quest-strip tile shows no Start button and the meter line "Training toward Sisters' Burial Grounds: N levels to go". At clvl 7: an offer row with a Start button (`Offer: ...`), easy to miss; the Return screen lists it under "Waiting for you to start" (V `desk_waiting.go`, `WaitStartTap`).
- bot.log: `grep -n "quest board:" bot.log | tail`; `grep -n "waiting: " bot.log`; `grep -n "goal" bot.log | tail` should show a level goal with kills, XP and area changes. `grep -n "kill drought\|no progress\|campaign stalled" bot.log` must be empty (a watchdog line means a real stall, not training).
- Remedy: nothing at clvl 5 (it is working); at clvl 7 tap Start on the Blood Raven offer. To speed up, set mode Farm (tile mode switch) or assign a farm route.

### (2) The 60-minute play-time cap parked the hero
`data/playcap/*.json` minutes 60, counted from the last player action; an auto-started quest does not reset it (V ADR 0036 item 6, `internal/bot/playcap.go`). A fresh hero that spent an hour on the Den, then trained, is parked: it goes home, stops all field work, state "Parked: waiting for you".
- Screen: need row "Parked: waiting for you" (V `cmd/d2bot/playcapwire.go:95`, id `playcap:parked`, warn severity) and a browser/launcher notice "d.idle: the hero is waiting for you"; the hero stands in town.
- bot.log: `grep -n "play-time cap" bot.log` gives "play-time cap reached: the hero idles in town until you act" (or "waiting for a safe moment to go home"). `grep -n "Parked: waiting for you" bot.log` for the state.
- Remedy: any accepted dashboard tap (Start, an equip) releases the gate; the cap restarts.

### (3) Route guard (low likelihood at clvl 5)
`route guard: andariel floor=10` style lines (V `internal/bot/routeguard.go:76-90`, `noteFloors`) are information lines for Normal: they log the effective clvl floor of the Monastery, Forgotten Tower and Andariel roads, logged once per change. They gate those roads, not the Den, Cold Plains or Blood Raven, so a clvl 5 hero is not stopped by them. A guard refusal that matters at clvl 5 is the potions/belt kind: `area not allowed now: <area>: route guard (belt 0)` or `(1 healing potions < 2)` (V test strings `boardrefusal_test.go`), which makes the hero go shopping or stay in town instead of walking out.
- Bot.log: `grep -n "route guard" bot.log | tail`; `grep -n "area not allowed now" bot.log`; `grep -n "needs_potions\|route_closed" bot.log`.
- Remedy: give the hero gold/potions (let it sell, or fund it); the guard clears once the kit is complete. There is no farm-below-floor idle loop: farm mode is the real leveling slice one rung below the readiness pick (V `docs/questboard.md` mode table), only the `idle` mode does nothing in the field.

### (4) A Barbarian-specific defect (U, nothing found, check these)
Nothing in the data singles the Barbarian out as blocked at clvl 5 (V: no class gate in the Den/Blood Raven rows; the melee floors apply). Candidates to check if the logs show nothing above:
- no belt potions / no gold after the Den: `grep -n "potion\|belt\|restock" bot.log | tail`, the route guard form above;
- gear: the player owns gear choices in the app (ADR 0036 item 2); an unarmed or unarmored hero levels badly, the tile says nothing about it;
- skill points: auto-spend defaults On (class default plan); check the Skills panel shows Bash/Frenzy points spent: `grep -n "skill point\|points" bot.log | tail`;
- the plan row is `active:false` (U whether the runtime uses it or the old progression rows; both are melee rows with the same Cold Plains window).

## 3. Owner checks, in order (one minute)
1. Dashboard: is there a "Parked: waiting for you" need? If yes, cause 2; tap anything (Start/equip).
2. Quest strip: read the meter line. "N levels to go" is cause 1 (working, wait or set Farm); "ready, tap Start" means tap Start on Sisters' Burial Grounds.
3. `grep -n "play-time cap\|route guard\|area not allowed\|kill drought\|campaign stalled\|quest board:" bot.log | tail -30`. Any of the last two is a real stall to report with the log.
4. Report the hero's clvl, belt/gold and whether the hero was in town or the field.

Open question for the owner: was the hero moving at all (walking, fighting), or standing in town? That separates causes 1 and 3 from cause 2.
