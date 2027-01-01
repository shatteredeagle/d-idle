---
id: TASK-59908
title: 'leanloop: a lean hero from clvl 13 farms far-below areas'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T15:42:00Z'
updated_date: '2026-12-15T20:59:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-15
dependencies: []
priority: medium
ordinal: 59503000
card: "leanloop"
branch: agent/leanloop
lane: parked
lane_note: "owner 2026-12-26 (popup): outcome not measured: reopen when a recipe night or door bench measures its metric (live_check) within the ten-card outcome cap"
verified: offline
evidence: "merged via queue #2928 (commit a0bce2c, 2026-12-11); not verified live"
live_check: "run the 0.1.9 recert row for a Normal lean hero (no portal, under 4 potions) at clvl 13+ and read the farm-area pick log: first two fields and areas with monster level <= clvl-6 are used; success = those areas appear in the run log with zero writes after start (`d2cheat ledger --since-run`)"
owns:
  - "internal/bot/resource.go"
  - "internal/bot/povertyfarm.go"
  - "internal/bot/leanfar_test.go"
exclusive: []
contracts: []
result: "Bot behaviour, owner-visible: a lean hero (no portal, under 4 potions, Normal) at clvl 13+ with at least 2 healing potions now explores further from town: the first two fields and areas with monster level <= clvl-6 (existing kitFloor tier row, no data change, config hash bfaf8094fdc6 unchanged); clvl 12 and below stay on the first field. Threshold 13 is a Go constant (no data field says 13; tier farFromLevel is 10). Offline tests only, not verified live."
board_note: "agent/leanloop card merged to origin/main (a0bce2c6bc, files in owns changed) despite status Deferred; closed by board-drift 2026-12-29 from git, not a live check"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Red-before runtime test, then fix: lean hero at clvl 13+ reaches areas the kitFloor tier opens; clvl 12 stays on the first field
<!-- AC:END -->
