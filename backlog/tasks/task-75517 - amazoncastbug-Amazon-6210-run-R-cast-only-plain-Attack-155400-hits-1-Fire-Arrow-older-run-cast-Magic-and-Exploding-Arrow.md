---
id: TASK-75517
title: 'amazoncastbug: Amazon 6210 run R cast only plain Attack (155400 hits, 1 Fire Arrow), older run cast Magic and Exploding Arrow'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T06:47:00Z'
labels:
  - bot
  - bug
  - lane-bot
dependencies: []
priority: medium
ordinal: 69283000
card: "amazoncastbug"
no_milestone: "from docs/probes/amazonboss-cause-2026-12-23.md ranked fix 4 (U)"
branch: agent/amazoncastbug
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "an earned Amazon rerun logs Magic Arrow or Exploding Arrow skill hits, not only Attack"
started: 2026-12-23
owns:
  - "internal/combat/amazoncastbug_note.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
U today. Run R (night-2026-12-23-R/SXAM6210): 155400 Attack hits, 1 Fire Arrow. Run L (night-2026-12-18-L): 18200 Magic Arrow, 6053 Exploding Arrow. Card only; study first (the owns note file is a placeholder: the worker puts the finding in docs/probes/amazoncast-cause-<date>.md and widens owns). Related: classdata profiles amazon rows, TestMainAttackSkillsHaveAKey, sololeveling_amazon_start points.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 cause named: why run R of seed 6210 cast only Attack (skill points, hotkeys, profile band, bow vs spear, requires) with log counts
- [ ] #2 Live check: an earned Amazon rerun logs Magic Arrow or Exploding Arrow skill hits, not only Attack (live check)
<!-- AC:END -->
