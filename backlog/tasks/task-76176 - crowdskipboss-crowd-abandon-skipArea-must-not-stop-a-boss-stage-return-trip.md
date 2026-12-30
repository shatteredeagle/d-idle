---
id: TASK-76176
title: 'crowdskipboss: crowd-abandon skipArea must not stop a boss-stage return trip'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-30T02:23:00Z'
labels:
  - bot
  - bug
  - lane-bot
dependencies: []
priority: medium
ordinal: 69523000
card: "crowdskipboss"
serves: "bot-pilot"
no_milestone: "from earned E2 evidence 2026-12-29"
branch: agent/crowdskipboss
lane: next
verify: live
verified: offline
result: "Verified live (Earned, writes after start 0, pin bbde249d6c; small sample): superseded by TASK-76180 (target-based discriminator); run 129512 had 4 area-37 crowd abandons with 0 crowd-skips; the 3 area skipped 37 lines are repeat-site death skips, unrelated. crowd-abandon during a running board boss script (bossRun) no longer skips the arena and the trip returns to it; non-boss unchanged; merged, not verified live: needs an earned E2 Sorceress rerun showing no area_banned after a crowd abandon in the boss arena"
live_check: "lane-lab earned E2 Sorceress rerun: no 'area_banned' after a crowd abandon in the boss arena"
started: 2026-12-29
owns:
  - "internal/bot/loop.go"
  - "internal/bot/loop_test.go"
  - "internal/bot/task.go"
exclusive: []
contracts: []
evidence: TestCrowdAbandonBossRunKeepsArena (Paladin, Sorceress, boss and normal); go test ./internal/bot on the lab
updated_date: '2026-12-30 03:33'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
E2 Sorceress 3600: crowd-abandon set skipArea(area, navSkip*4) and trip returnTo 0 (loop.go:1070-1082), so the planner never went back to Catacombs 4 (task.go:395, gate.go:375). Decision: coordinator accepted 2026-12-29 (TASK-76172 step 3); small card; touches loop.go which is not the hot file. Do NOT touch the chicken.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 On SafetyCrowdAbandon during a boss stage trip the 600 s skipArea does not ban the boss area and the trip returns (returnTo not 0)
- [x] #2 A test shows normal crowd-abandon (non boss) still skips the area; tests for Paladin and Sorceress
- [x] #3 Live check: lane-lab earned E2 Sorceress rerun: no 'area_banned' after a crowd abandon in the boss arena (live check)
<!-- AC:END -->
