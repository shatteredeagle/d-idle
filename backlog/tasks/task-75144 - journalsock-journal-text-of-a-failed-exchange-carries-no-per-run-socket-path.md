---
id: TASK-75144
title: 'journalsock: journal text of a failed exchange carries no per-run socket path'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-19T18:13:00Z'
labels:
  - bot
  - bug
  - lane-core
milestone: m-14
dependencies:
  - TASK-75111
priority: medium
ordinal: 69071000
card: "journalsock"
branch: agent/journalfix
lane: next
verified: offline
owns:
  - "internal/d2dctl/journal.go"
  - "internal/d2dctl/journal_test.go"
exclusive: []
contracts: []
result: "merged (7a635067a0): a failed exchange's journal text masks the per-run socket path. Box 3 met by stretch 3 (TASK-75169): d2ddet compare on raw journals of every pair passes all game ends with no filter. Closed by backlog cleanup 2026-12-20. Headless d2d, not the live game."
evidence: "7a635067a0; docs/probes/sr-p5-t6-stretch3.md (raw journals, no -ignore and no filter, identical through all four game ends)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From sr-p5-t6-stretch section 5 (V): at the end of each game the bot sends save, quit and then one state that fails; the digest text contains the per-run socket path (fail:write unix @->.../d2d-st-A.sock: broken pipe), so every pair differs at record 79247 for a harness reason (the record was compared on copies with the name replaced). journal.go is also owned by journalloud, statemask, itematpin and dxhashfirsta: sequence them, or fold into journalloud if the coordinator prefers. Full text: docs/research/devctl-exit-cards-2026-12-19.md (position in docs/research/devctl-exit-plan-2026-12-19.md section 5.1). Records tagged V, S or U.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 a failed exchange's journal digest text is 'fail' plus the error class, with no path
- [x] #2 test with two different socket paths gives equal digests
- [x] #3 d2ddet compare on raw journals of a pair no longer reports a false divergence at the first game end
<!-- AC:END -->
