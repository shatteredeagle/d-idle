---
id: TASK-75389
title: 'necrogate: Necromancer Andariel row stages with an empty kit'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-22T16:53:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 69230000
card: "necrogate"
no_milestone: "worker card"
branch: agent/necrokit
lane: next
verify: live
verified: U
result: "merged, not verified live: Necromancer Andariel row pullMinPotions 1 -> 4 (preAntidotes and carryAntidotes were already 8 on main); no class literal in Go; Paladin row pinned unchanged by test; cfgpin hash unchanged"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "earned arm level.fresh-andariel-necro-b seeds 2860-2863 on the shipping engine: boss decision lines show antidotes and potions above 0 at stage-retreat, boss life at stage-retreat, zero writes after start"
evidence: "merge 08f2c88177 of agent/necrokit on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open"
owns:
  - "internal/boss/encounters.json"
  - "internal/boss/encclass_test.go"
  - "internal/boss/yield_test.go"
  - "internal/boss/lines_test.go"
  - "docs/probes/necrogate-2026-12-22.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Probe docs/probes/necrogate-2026-12-22.md: the Necromancer arms reach Andariel (2860, 2862, 2863) but stage with an empty kit and never get her below 71 percent; the road floor is not the block.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 encounters.json necromancer row: pullMinPotions above 1 (4); carryAntidotes/preAntidotes already 8/8, with a Go test reading the row
- [x] #2 docs/probes/necrogate-2026-12-22.md names the blockers with V/U tags
- [ ] #3 Live check: earned arm level.fresh-andariel-necro-b seeds 2860-2863 on the shipping engine: boss decision lines show antidotes and potions above 0 at stage-retreat, boss life at stage-retreat, zero writes after start (live check)
<!-- AC:END -->
