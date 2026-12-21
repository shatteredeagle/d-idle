---
id: TASK-74377
title: 'uislice: Hero section shows the build plan, the why and the zone coverage'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-13T18:51:00Z'
labels:
  - watch
  - feature
  - lane-ui
milestone: m-19
dependencies: []
priority: medium
ordinal: 68740000
card: "uislice"
result: "Connection banner gives per-error advice with Retry, Session keeps errorKind (401 reads unauthorized) and retryNow, About line under Settings, feed_gold_test formatting fixed. The Hero cards are covered by uihero. mac.sh check (format, analyze, 287 tests) passed on the lab Mac; not run against a live bot. Closed Done 2026-12-20 (verify6): verified offline, needs no further live check."
branch: agent/uislice-1
lane: next
verified: offline
evidence: "merged via queue #3186 (commit 3e63bea, 2026-12-13); not verified live. Closed 2026-12-20 (backlog cleanup verify6): Flutter widget/golden tests on the lab Mac against fixture or fake data; real-bot UI checks are kept on the open UI rows (74347, 74379, 74380, 74382, 74383, 74385)"
owns:
  - "ui/"
exclusive: []
contracts: []
updated_date: '2026-12-15 19:47'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Hero section shows plan name, style and level milestones from /api/hero
- [x] #2 Hero section shows state, why now/change/next, queue, explored, ether, difficulty
- [x] #3 Widget tests pass on the lab Mac (flutter test)
<!-- AC:END -->
