# Gate conflicts: where our own sources disagree (2026-12-08)

> status: current (agent gateconf, branch agent/gateconf, TASK-21400). Docs only: no Go, no data, no knob changed. Author: Claude (agent gateconf).
> Follows [gates-synthesis](gates-synthesis-2026-12-08.md) section 4. Tags: V = I read the loader or file at the cited line in this worktree; S = taken from the synthesis or a register without re-reading; U = my inference.
> "Runtime" means a call path outside tests and the `reachcheck`/`sweep` tools.

## 1. Conflicts and who the runtime reads

| # | Question | Source 1 | Source 2 | Read at runtime (V) | Dead or other layer | Proposed single owner |
|---|---|---|---|---|---|---|
| 1 | Resist floor to enter Nightmare / Hell | `internal/leveler/resistgate.go:13-14` 20 / 25 post-penalty | `data/questboard/readiness.json:11` `kit.minResist` nm 10 / hell 30 (lowest of four, not post-penalty) | BOTH, at different points: `leveler.ResistGate` from `internal/bot/plan.go:730` and `internal/task/hell.go:63` (hard entry refusal); `questboard/readiness.go:253` (board reason `kit_resist`, a word, not a wall) | none dead; they contradict (a hero at 15 passes the hard gate for NM and reads "weak resist" on the board; at 28 the reverse in Hell). `actgates.json:8-15` `minResist` 0 is a third value (Normal act-boss rows only, `plandata/actgates.go:120`) | `leveler/resistgate.go` (it is the one that refuses); make readiness.json derive from it or drop `kit.minResist` |
| 2 | Act 2 area level and life floors | `internal/plandata/admission.json` roads (e.g. claw viper l.14: 18/20, life 180/100; duriel l.20: 24/26, life 220/220) | `internal/plandata/act2plan.json` slices (claw viper `entry` 21, l.112; `min_max_life` 180 l.118; duriel row l.28-40: life melee 220 / caster 150) | `admission.json` only: `admit.Load()` from `bot/earlyroute.go:45`, `bot/povertyfarm.go:47`, `combat/arrival.go:36` | `act2plan.json` floors: loaded by `reach/reach.go:251` (reachcheck) and `sweep/gen.go:245` only, never by the bot. `TestAct2PlanShape` forbids a plan life gate under its road, so the life side is kept in step by a test, the level side (21 vs 18/20) is not | `admission.json` for floors; `act2plan.json` keeps entry/exit as a chooser only |
| 3 | Same Act 2 floor, third home | `data/questboard/act2.json` `legacyFloor` (act2plan.json l.100,118 cite it: Tainted Sun 18/20, Halls 20/22) | admission.json | `questboard` quest rows (board words) | n/a | `admission.json`; legacyFloor stays display |
| 4 | Andariel level | `actgates.json:8-15` caster 18, melee 15/14, Paladin 18 | the same file's `tags.level` (l.21): "auto-start takes the low end of that range (15-17 Paladin, 16-18 Sorceress)" | `actgates.json` class rows (the values) | the `tags.level` text: stale, rows read 18 (S synthesis 4.5, V l.21 still says low end) | the rows; fix the tag text |
| 5 | Den of Evil level | knobs `campaign.denMinLevelCaster` 5 / `denMinLevelMelee` 3 (`docs/knobs.md:432-433`) | `data/questboard/act1.json:67-70` `legacyFloor` 1/2/3; `NoKitMinLevel` (`task/campaign.go:20`) | knobs for the campaign entry; legacyFloor for board words (S) | none dead | knobs (one place, SoloLeveling clvl 1 per the synthesis, A19) |
| 6 | Forgotten quest level | `task/campaign.go:123` `add(QTower, ..., 14)` | `data/questboard/act1.json` row, register A 15/14 merc, B 16 life-unreadable (S synthesis 4.4) | campaign.go entry for the walk; board floor for words (U which wins when both apply) | n/a | `task/campaign.go` or data row, one only |
| 7 | Death budget | `internal/task/executor.go:70-71` `MaxDeaths` 3 per step, park | `internal/goals/settings.go:16` `MaxDeaths` 5 per goal | both (different units: step vs goal) | n/a | keep two units but name them differently; `bot.pauseDeathsPerHour` 8 (`docs/knobs.md:313`) is a third, per hour |
| 8 | Boss gate Andariel: act gate vs boss floor | `actgates.json` 18 | `boss` floor 11 / 10 merc (register B8, S) | S: board act gate decides start; floor is the script's own abort | n/a | `actgates.json` for start, one number named for abort |

Ten more same-value-different-names pairs are listed in the synthesis (section 4 item 9); I did not find them to carry different numbers.

## 2. Duplicate ids and clashing cards (V by script)

- Duplicate register ids: none. The four registers use disjoint prefixes (A01-A47, B01-B47, C01-C60, D plus G/L/M/R/T rows); no id repeats inside a register or across them. The duplicates are one gate under two ids, not one id twice: A18=C21, A19=B39, A20=B38, A23/A24=B07, A25=B05, A26=B06, A28=B50, A35=B36, B30=C48, B31=G10, C54=G11, C67=R2, C70=A02, A21=T8, C55=T3 (list in the synthesis). Where they differ in number: A21 vs T8, C55 vs T3.
- Backlog task ids: no id (`id:`) and no `card:` key is used twice under `backlog/tasks/`. Shared `branch:` values exist by design (one branch, many cards, e.g. agent/skillmatrix, agent/catalog, agent/kolbotlane2, agent/slbuilds).
- Card-id clash: none found. (If the brief meant `levelfresh.json` rows, the sorc-c note named the wrong build table; fixed in the same branch.)

## 3. Proposed single owners (no change made)

1. Resist floors: `leveler/resistgate.go`; readiness.json `kit.minResist` and actgates `minResist` read it or go.
2. Act 2 floors: `admission.json`; act2plan keeps entry/exit chooser; drop `min_max_life` from act2plan (synthesis A35) or generate it.
3. Andariel start level: `actgates.json` rows; rewrite `tags.level`.
4. Den and the Forgotten quest: the campaign knobs/entries; legacyFloor is display text.
5. Death counters: keep step and goal units, document in `docs/knobs.md`.

## 4. Resolution (card gateown, 2026-12-10)

One owner per gate number is now recorded in `data/gates/owners.json` and checked by `TestGateOwnersRegistry` (every named file and key exists). Data and a test only; `go run ./cmd/effcfg --app --check` still holds config bfaf8094fdc6 (V, run before and after). Status per row: 2 pinned (act2 golden test), 3, 5, 6 display copies, 7, 8 different units, 4 closed (tag text already fixed). Row 1 stays OPEN: making readiness.json `kit.minResist` (10/30) follow `leveler/resistgate.go` (20/25 post-penalty) changes board words and needs a decision, so it was not touched.
