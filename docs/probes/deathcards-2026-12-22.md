# Death-by-area cards: catafarm, cave1 (2026-12-22)

> status: current, docs only (cards catafarm TASK-75421, cave1 TASK-75422). Read-only on code and data; nothing ran, no game. Source `origin/main` 94cb6b28f4 opened by hand. Tags: V = read in the named file or produced by the command below; U = not shown. The lab numbers were re-run here (2026-12-22, read-only, no game).

## Input (V: `python3 -I ~/.cache/tick/deaths_by_area.py` (run 2026-12-22 on 94cb6b28f4's worktree, reads the 25 arms of `~/.cache/andyrecert/night-2026-12-18-L/`))
Output: 510 Sorceress deaths over 25 arms (K 4, L 4, M 3, N 3, O 5, QD 3, QN 3). Cathedral 116 + Catacombs 1 123 + 2 54 + 3 44 + 4 62 = 399 = 78%. Catacombs 1-3 at clvl 15+ = 123 + 54 + 44 = 221 over ALL Sorceress arms (43% of 510; every one of them clvl 15+); in the Fire Ball rows alone (K-O, QD; 312 deaths) it is 110 + 48 + 37 = 195, Cave 1 59, Cathedral 25, Stony Field 11. Nova row (QN, 198): Cathedral 91, Catacombs 4 62, Catacombs 1 13, 3 7, 2 6, Inner Cloister 5. Cave 1: 60 deaths, 48 at clvl 1-9, 12 at 10-14. Correction: the "Fire Ball farming Catacombs 1-3 = 221" figure is the all-Sorceress count; the Fire-only count is 195. The per-visit and per-kit fields are not in the table (U).

## catafarm
- Row: Normal sorceress band `catacombs`, areas [36,35,34], clvl 13-21, ungated (`internal/plandata/farmband.json:725`, V). The gated Pit and Tamoe rows are `fallback` and run only when the Catacombs are guard-closed (`farmband.json:4`, `internal/bot/plan_farmband.go:92-129`, V). Life 112 to 116 at clvl 14 to 17 (V, `sorceress-deaths-2026-12-18.md`) never moves the hero off it.
- Proposal: add `gates.minLife 140` to that band (option A; B cut maxLevel, C drop area 34). U: what the picker returns at life 115 (it may fall back to the shipped Catacombs rows, `progression-normal.json:131-145`), so the card's first criterion is that unit test.

## cave1
- clvl 6-9: band `caves` (`farmband.json:681`) and `progression-normal.json:42`. clvl 1-5: only the broke or recovery lists, `safeTier` (`internal/bot/broke.go:37`) and `recoveryXPTier` (`internal/bot/recoveryxp.go:14`), which are code, narrowed by the kit gate (`kitgate.go:18`, knobs `resource.recoveryKitGate`, `resource.kitGateLevel` 8).
- No admission road row covers areas 9 and 13 (`internal/plandata/admission.json`, V). Mitigation: a new road row `act1_caves` (data, option A) or band minLevel 8 (B); dropping 9 and 13 from the code maps is a separate code card (C).

## Not in scope
Sorceress Andariel gate: NONE (`slgate-none`); no quest gate level, antidote field or `andarielGateFromPlan` flip in either card.
