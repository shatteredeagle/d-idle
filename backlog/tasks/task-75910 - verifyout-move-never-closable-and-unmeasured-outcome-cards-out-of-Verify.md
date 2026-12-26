---
id: TASK-75910
title: 'verifyout: move never-closable and unmeasured outcome cards out of Verify'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-26T14:55:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69407000
card: "verifyout"
no_milestone: "board hygiene"
branch: agent/verifysweep
lane: next
verified: U
result: "merged, board hygiene only: 56 never-closable (class N) cards Deferred, lane parked, lane_note names the trigger; 41 unmeasured outcome (class O) cards Deferred with 'outcome not measured'; ten outcome cards stay in Verify (75302 75373 75374 75386 75333 75543 75545 75546 75548 75803); 8 dead dependency lines dropped; not verified live, no code"
evidence: "python3 -I tools/backlog/hygiene.py --check --vs origin/main ok; python3 -I tools/backlog/check.py 0 findings; tools/preflight-local.sh"
controls: "n/a: board edit, no run"
owns:
  - "backlog/tasks"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner decision 2026-12-26 (popup): never-closable cards leave Verify and outcome cards are capped at ten in progress. Done when: the cards sit in Deferred with lane_note triggers and hygiene is not worse than main.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 56 never-closable cards Deferred with a named trigger; 41 unmeasured outcome cards Deferred, ten kept in Verify
<!-- AC:END -->
