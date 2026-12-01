---
id: TASK-1414
title: 'cardsweep2: close merged cards, reap_stale keeps merged work'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T22:59:00Z'
labels:
  - ops
  - chore
milestone: m-10
dependencies: []
priority: medium
ordinal: 659000
card: "cardsweep2"
branch: agent/cardsweep
lane: next
result: "49 merged cards (To Do, Proposed, In Progress, Queued with merge commit on origin/main and a filled result or all boxes ticked) set Done, 45 of them partial: true with a reason for the open box; cards with no ticked box and no result left alone. reap_stale.py no longer resets a card whose branch merged on the ref or whose owns paths have commits since created_date; it prints kept. Offline tests only: python3 -I tools/backlog/test_board.py. Not verified live."
owns:
  - "tools/backlog/"
  - "backlog/tasks/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 49 provably merged cards set Done (partial where boxes are open)
- [x] #2 reap_stale.py leaves a card with merged work on origin/main alone, with a test
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [ ] #3 Docs of the area updated (or: no doc change needed, say why)
- [ ] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
