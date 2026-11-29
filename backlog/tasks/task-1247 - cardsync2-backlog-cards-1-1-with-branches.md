---
id: TASK-1247
title: 'cardsync2: keep backlog cards 1:1 with branches (shared-branch groups, card-state check, drift json)'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-11-29T16:52:00Z'
labels:
  - ops
  - chore
dependencies: []
priority: medium
ordinal: 588000
card: "cardsync2"
branch: agent/cardsync
lane: next
ship: on
evidence: python3 -I tools/backlog/test_cardstate.py, test_new_task.py, test_check.py, test_drift.py and tools/ci/test_ownscheck.py green; cardstate line in tools/ci/check.sh output
owns:
  - "tools/backlog/"
  - "tools/ci/ownscheck.py"
  - "tools/ci/test_ownscheck.py"
  - "tools/ci/check.sh"
  - "docs/backlog-howto.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: auto-done skips cards that share a branch or whose branch name differs; 231 cards drifted. Done when: the branch key is written at creation, several cards per branch are a documented group, and card state is checked before merge.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 new_task.py writes branch: from the git branch or --branch and reports a shared-branch group
- [ ] #2 ownscheck.py checks the union of owns of every card whose branch: is the branch, with tests
- [ ] #3 check.py validates branch: and partial/partial_reason
- [ ] #4 cardstate.py warns (CARDSTATE_STRICT=1 fails) on missing result or unticked boxes for the branch's cards; called by tools/ci/check.sh
- [ ] #5 drift.py --json prints counts and card ids per category
- [ ] #6 docs/backlog-howto.md section One branch, many cards
<!-- AC:END -->
