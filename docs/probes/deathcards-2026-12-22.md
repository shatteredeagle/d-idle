# Death-by-area cards: catafarm, cave1 (2026-12-22)

> status: current, docs only (cards catafarm TASK-75421, cave1 TASK-75422). Read-only on code and data; nothing ran, no game. Source `origin/main` 94cb6b28f4 opened by hand. Tags: V = read in the named file; U = not shown, or a number relayed from the lab read and not re-run (`~/.cache/tick/deaths_by_area.py` was not run here).

## Input (U, relayed by the lab lane)
510 Sorceress deaths over 25 arms. Cathedral plus Catacombs 1-4 = 78%. Fire Ball arms (312): Catacombs 1 110, Cave 1 59, Catacombs 2 48, Catacombs 3 37, Cathedral 25. Nova arms (198): Cathedral 91, Catacombs 4 62. Cave 1: 48 of 60 at clvl 1-9. The per-visit and per-kit fields are not in the table.

## catafarm
- Row: Normal sorceress band `catacombs`, areas [36,35,34], clvl 13-21, ungated (`internal/plandata/farmband.json:725`, V). The gated Pit and Tamoe rows are `fallback` and run only when the Catacombs are guard-closed (`farmband.json:4`, `internal/bot/plan_farmband.go:92-129`, V). Life 112 to 116 at clvl 14 to 17 (V, `sorceress-deaths-2026-12-18.md`) never moves the hero off it.
- Proposal: add `gates.minLife 140` to that band (option A; B cut maxLevel, C drop area 34). U: what the picker returns at life 115 (it may fall back to the shipped Catacombs rows, `progression-normal.json:131-145`), so the card's first criterion is that unit test.

## cave1
- clvl 6-9: band `caves` (`farmband.json:681`) and `progression-normal.json:42`. clvl 1-5: only the broke or recovery lists, `safeTier` (`internal/bot/broke.go:37`) and `recoveryXPTier` (`internal/bot/recoveryxp.go:14`), which are code, narrowed by the kit gate (`kitgate.go:18`, knobs `resource.recoveryKitGate`, `resource.kitGateLevel` 8).
- No admission road row covers areas 9 and 13 (`internal/plandata/admission.json`, V). Mitigation: a new road row `act1_caves` (data, option A) or band minLevel 8 (B); dropping 9 and 13 from the code maps is a separate code card (C).

## Not in scope
Sorceress Andariel gate: NONE (`slgate-none`); no quest gate level, antidote field or `andarielGateFromPlan` flip in either card.
