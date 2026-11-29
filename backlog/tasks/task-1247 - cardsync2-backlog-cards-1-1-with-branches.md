---
id: TASK-1247
title: >-
  cardsync2: keep backlog cards 1:1 with branches (shared-branch groups,
  card-state check, drift json)
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T16:52:00Z'
updated_date: '2026-11-29T17:10:00Z'
labels:
  - ops
  - chore
milestone: m-10
dependencies: []
priority: medium
ordinal: 588000
card: "cardsync2"
branch: agent/cardsync
lane: next
ship: on
evidence: python3 -I tools/backlog/test_cardstate.py, test_new_task.py, test_check.py, test_drift.py and tools/ci/test_ownscheck.py green; cardstate line in tools/ci/check.sh output
result: "new_task.py writes branch: (git branch or --branch, harness worktree branches refused); several cards may share one branch: key (a branch group) and ownscheck allows the union of their owns; cardstate.py checks result and boxes or partial plus partial_reason per card of the branch (WARN, CARDSTATE_STRICT=1 fails), run by tools/ci/check.sh; drift.py --json and D over whole groups; check.py validates branch and partial; doc section One branch, many cards. Offline tests only, nothing live (not needed). Build-specific: none."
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
- [x] #1 new_task.py writes branch: from the git branch or --branch and reports a shared-branch group
- [x] #2 ownscheck.py checks the union of owns of every card whose branch: is the branch, with tests
- [x] #3 check.py validates branch: and partial/partial_reason
- [x] #4 cardstate.py warns (CARDSTATE_STRICT=1 fails) on missing result or unticked boxes for the branch's cards; called by tools/ci/check.sh
- [x] #5 drift.py --json prints counts and card ids per category
- [x] #6 docs/backlog-howto.md section One branch, many cards
<!-- AC:END -->
