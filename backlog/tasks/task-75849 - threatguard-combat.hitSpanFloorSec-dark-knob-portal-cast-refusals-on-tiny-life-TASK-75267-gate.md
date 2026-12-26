---
id: TASK-75849
title: 'threatguard: combat.hitSpanFloorSec dark knob, portal cast refusals on tiny life (TASK-75267 gate)'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-25T23:16:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies: []
priority: medium
ordinal: 69395000
card: "threatguard"
no_milestone: "TASK-75267 gate failed after portalms; coordinator ask 2026-12-25"
branch: agent/threatcard
lane: parked
verified: U
result: "superseded by bot.castGuardMode 2 (game.exe read, decomp-row25): game.exe has no hostile or low-life gate for a pack-click portal, so the guard is a bot choice; the dark knob combat.hitSpanFloorSec never shipped (branch agent/threatguard unmerged, not queued)"
evidence: "Phase 1 replay of SXPT6684 (171 refusals, all obsKnown, 4-19 hp/s); ~/.cache/tick/decomp-row25.md; lane-lab pair bot.castGuardMode 2 vs 0 decides"
owns:
  - "backlog/tasks/"
lane_note: "parked: superseded by bot.castGuardMode 2, coordinator 2026-12-26"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Replay of SXPT6684: all 171 refusals had obsKnown true; 139 at life 50 or less. Done when the dark knob ships; live check: lane-lab pair knob 3 vs 0, refused per virtual hour vs gate 2, deaths in a portal cast.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Phase 1 replay of the 171 refusals of SXPT6684 classified (report)
- [x] #2 knob combat.hitSpanFloorSec built on the unmerged branch, then dropped (superseded by bot.castGuardMode 2)
- [x] #3 rig tests (on the unmerged branch): knob 0 equals today; knob on flips the small-hit case on two life bars and still refuses a large hit
<!-- AC:END -->
