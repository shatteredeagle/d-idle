---
id: TASK-75177
title: 't6stretch5: stretched T6 (60000 ticks, autoloot on) on current main, six runs, committed tree only'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-20T16:28:00Z'
labels:
  - d2d
  - d2d-measure
  - lane-lab
milestone: m-14
dependencies: []
priority: medium
ordinal: 69095000
card: "t6stretch5"
branch: agent/board-1220b
lane: next
verified: U
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
result: "not started: card only"
controls: TODO
owns:
  - "docs/probes/sr-p5-t6-stretch5.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Review F5: the stretched T6 is green on no commit; stretch 3 ran a throwaway merge plus an uncommitted diff, one seed. Run on a clean checkout of origin/main (all six fixes merged: yieldclock, featsread, runendfreeze, waitpoll, keytick, journalfix), headless on the worker host, six runs, report equal checkpoints and the first diverging tick if any. The worker host is the owner's full-use grant; one run per core pair, nice 19.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Six stretched runs on a clean main commit named in the doc, compare output pasted
- [ ] #2 Result states green or the first diverging tick and its cause (V or U)
<!-- AC:END -->
