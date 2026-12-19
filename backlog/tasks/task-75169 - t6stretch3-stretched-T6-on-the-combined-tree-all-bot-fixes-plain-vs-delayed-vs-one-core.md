---
id: TASK-75169
title: 't6stretch3: stretched T6 on the combined tree (all bot fixes), plain vs delayed vs one-core'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-19T23:28:00Z'
labels:
  - docs
  - probe
  - lane-lab
milestone: m-14
dependencies: []
priority: high
ordinal: 69089000
card: "t6stretch3"
branch: agent/t6stretch3
lane: next
verified: U
controls: TODO
owns:
  - "docs/probes/sr-p5-t6-stretch3.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Evidence before the code batch merges: featsread worker saw the one-core pair still diverge at tick 5455 (guard fire missing in one run) on a tree WITHOUT guardreg (bc715908b); this run adds it. Headless d2d, lab worker host, nice 19, at most 1 d2d at a time, load under 8.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 five same-seed headless runs (seed 23, 60000 ticks, autoloot on): plain A, plain twin, delayed (D2DCTL_DELAY_MS=8, over 10 wall minutes), one-core alone, one-core pair, on a bot built from main merged with agent/journalfix, keytick, guardreg, yieldclock, featsread and waitpoll; d2ddet compare with no filter and no -ignore
- [ ] #2 verdict identical to the end of all games for every pair, or the first divergence per pair with record, game, tick and the first differing command with file and line
- [ ] #3 the pinned divergences seen before (game 2 tick 1826 dump quests; tick 5455 missing guard fire) are named as gone or still present
<!-- AC:END -->
