---
id: TASK-76180
title: 'crowdskipboss2: crowd-abandon keeps the boss arena by target, not by the live bossRun flag'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-30T05:45:00Z'
labels:
  - bot
  - bug
  - lane-bot
dependencies: []
priority: medium
ordinal: 69525000
card: "crowdskipboss2"
serves: "bot-pilot"
no_milestone: "follow-up to TASK-76176 from earned E2 evidence"
branch: agent/crowdskipboss2
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "lane-lab earned E2 Sorceress rerun: after a crowd abandon in Catacombs 4 no 'area skipped 37' and no 'area_banned' hold"
started: 2026-12-30
owns:
  - "internal/bot/loop.go"
  - "internal/bot/loop_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
TASK-76176 keyed the exemption on r.bossRun.Load(); in E2 Sorceress 3603 (pin 03e76d4367, ~/.cache/e2-out/c-arena.andariel.sorceress.from-earned-save-3603 L16870-16893, L17407-17410) the boss run had already ended ('the hero own safety exit ended the run', 'boss run cancelled from outside') before SafetyCrowdAbandon fired, so the normal skipArea banned Catacombs 4 ('area banned after repeated deaths' hold). Decide boss stage from the target (arena of an unfinished board boss chunk or a boss-runner stage trip), not the live flag. Coordinator go 2026-12-30.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Crowd-abandon in the arena of an unfinished board boss chunk (or a boss-runner stage trip) does not skipArea and returns there, also when the boss run already ended
- [ ] #2 Tests: already-ended boss run case for Paladin and Sorceress; normal crowd-abandon in a non-boss area still skips
- [ ] #3 Live check: lane-lab earned E2 Sorceress rerun: after a crowd abandon in Catacombs 4 no 'area skipped 37' and no 'area_banned' hold (live check)
<!-- AC:END -->
