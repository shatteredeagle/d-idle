---
id: TASK-75375
title: 'sorcfloors: hold the Sorceress Andariel start at the real act gate in scenario runs'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-22T14:57:00Z'
labels:
  - bot
  - research
  - lane-bot
dependencies: []
priority: medium
ordinal: 69227000
card: "sorcfloors"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/sorcfloors
lane: next
verify: live
verified: offline
result: "closed obsolete, not verified live: superseded by owner decision 2026-12-22 (keep slgate-none, Fix B declined); Fix A moved to lab card tapsafe (tap.go); design note kept, no code"
partial: true
partial_reason: "closed as superseded by owner decision 2026-12-22 (keep slgate-none, Fix B declined); Fix A moved to lab card tapsafe (tap.go); design note kept, no code: open boxes will not be built"
live_check: "a Sorceress recert arm shows no Andariel attempt below the gate level"
evidence: "commit b91366bd99 on origin/main records the decision; closed by board-drift-1229d"
board_note: "closed obsolete/superseded by board-drift-1229d (verified against git)"
owns:
  - "backlog/tasks/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Sorceress Andariel attempts in recert arms run at clvl 11 to 17, so they do not measure real play. Done when: the gate that real play uses also holds the scenario path. DESIGN NOTE (scoping only, nothing implemented; config-changing: YES).

Findings (V = read in the code at origin/main d902c725a2):
- V: the board gate is `internal/bot/actgate.go` `applyActGates`: it only lowers the readiness word to risky below the `plandata/actgates.json` row; it is "advice, never a wall" and a player Start tap is never held (json note, docs/questboard.md). The scenario tapper (`cmd/d2scenario/tap.go` ~l.388) taps any Start whose action is not Disabled and never reads `Readiness`, so it behaves as an impatient player. That is the whole reason the gate is skipped.
- V: the Sorceress class row in `actgates.json` is `level 1 / levelMerc 1, kitLevel 18 / kitLevelMerc 18` (slgate-none): the gate level is deliberately none; 18 is only where kit shopping starts. `quests.andarielGateLevel` (default 11) also overrides the Andariel row level. The 8 antidotes and merc are not in the Sorceress row at all (no antidote field in the file; `task.BossGate` Andariel needs Antidotes 2).
- V: the in-bot wall (`internal/task/gate.go` floor, `andarielfloor.go`) uses `boss_levels.go` sorceress row {14,13,11,10} plus knobs; the actgates row feeds it only under `boss.andarielGateFromPlan` (default 0, dark-launch). `task.TryActive()` zeroes the floor for an owner "try".
- So there are two fixes, neither pure wiring: (A, lab lane, tap.go) the tapper skips Start unless the chunk readiness is safe (or a tap flag allows risky); code only, no bot change. (B, bot lane, config) make the data real: Sorceress `level` 18 (merc 18), antidotes 8 added to the row, `quests.andarielGateLevel` and/or `boss.andarielGateFromPlan` set to 1. B changes plandata and a knob default, so it is queued one at a time by the coordinator and reverses an owner decision (slgate-none, 2026-12-20).
- Recommended: A first (no config), then B only on the owner word. Two-build test needed for B (Sorceress + Paladin rows).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Design note answers where the gate lives and why the scenario path skips it
- [x] #2 Decision recorded (owner 2026-12-22 via coordinator: keep slgate-none; Fix B declined: no Sorceress gate level 18, no antidote field, no andarielGateFromPlan flip; Fix A = lab lane tap.go card tapsafe). Decision recorded: which knob or plan row changes, and who owns tap.go
- [ ] #3 (moved to the tapsafe card, lab lane) Live check: a Sorceress recert arm shows no Andariel attempt below the gate level (live check)
<!-- AC:END -->
