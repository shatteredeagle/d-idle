---
id: TASK-2200
title: 'andystage: Andariel staging gaps (pull hold, merc potion line 75)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-05T20:00:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: high
ordinal: 2200000
card: "andystage"
no_milestone: "owner priority 2026-12-05: implement what the research found"
branch: agent/andystage
lane: parked
verified: offline
partial: true
partial_reason: "the no-regression arena runs (6 arms of 8) are queued behind a full Mac lab; launcher and handoff in the lab dir; box 3 stays open"
result: "merged, not verified live: open box needs a live or lab run (no-regression check: kills of 8 per arm for Paladin and Sorceress with A/A (docs/probes/andystage-2026-12-05.m); closed by board-drift-1229d after a git check of the merge. Earlier result: Pull hold (pullHoldMs 3000 radius 30 on the Paladin, unscoped and Sorceress Andariel rows; knob boss.pullHold default 1), merc potion line 75, tests for Paladin and Sorceress, all ON (the away-cell density rule is main's from kolbotlane2; mine was dropped). Offline tests green. NOT verified live: the arena no-regression check (kills of 8, A/A) has not run yet. escapecc (2030) and Necromancer items not implemented. Cleanup 2026-12-20: stays Verify (partial): only the no-regression arms remain; the card's own away-density item is already on main via kolbotlane2."
live_check: "Arena or earned Paladin and Sorceress Andariel rows, 8 seeds per arm with an A/A pair (box 3, docs/probes/andystage-2026-12-05.md); success: kills per arm not below the control; the pull hold shows as the boss pullHold step in the log"
board_note: "merged despite Deferred; status corrected by board-drift-1229d (git check of the merge)"
owns:
  - "internal/boss/encounters.json"
  - "internal/boss/encounter.go"
  - "internal/boss/run.go"
  - "internal/boss/pullhold_test.go"
  - "internal/env/tuning_boss.go"
  - "internal/env/tuning_merc.go"
  - "internal/merc/logs_test.go"
  - "internal/combat/position.go"
  - "internal/combat/pure_test.go"
  - "internal/combat/mercfield_test.go"
  - "cmd/d2bot/boss.go"
  - "docs/knobs.md"
  - "docs/contracts/merc-policy.md"
  - "internal/merc/gear_test.go"
  - "docs/research/andariel-staging-2026-12-05.md"
  - "docs/probes/andystage-2026-12-05.md"
  - "data/seeds/heldout.d/andystage.json"
  - "data/darklaunch/boss.pullHold.json"
evidence: "merge e59bce1708 on origin/main changed files under the card owns (git diff --name-only e59bce1708^1 e59bce1708); drift.py code D before; board-drift-1229d"
exclusive: []
contracts:
  - "docs/contracts/merc-policy.md"
updated_date: '2026-12-07 21:47'
lane_note: "owner 2026-12-26 (popup): outcome not measured: reopen when a recipe night or door bench measures its metric within the ten-card outcome cap. Owner 2026-12-28 (drift triage Q21): stays parked."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Cards 2026, 2027, 2029 (and 2030, 2063 read): implement the gaps the Kolbot read and the community sweep found, ship ON, then a no-regression check of the Andariel gate cell (Paladin and Sorceress clvl 18). 2030 escapecc is not implemented (Barbarian and Necromancer only).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 research doc: what exists, what the sources add, what is implemented
- [x] #2 pull hold (pullHoldMs, knob boss.pullHold), merc potion line 75, away cell density term, tests for two classes
- [ ] #3 no-regression check: kills of 8 per arm for Paladin and Sorceress with A/A (docs/probes/andystage-2026-12-05.md)
<!-- AC:END -->
