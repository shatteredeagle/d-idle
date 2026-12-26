---
id: TASK-75321
title: >-
  prochyg: hygiene ratchet as a hermetic delta against main, check.sh path
  filter for self-tests
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-21T18:45:00Z'
updated_date: '2026-12-21T19:29:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69192000
card: "prochyg"
no_milestone: "process wave R1"
branch: agent/prochyg
lane: parked
lane_note: "owner 2026-12-26 (popup): never closable by oracle or arm, left Verify; process: reopen when the observed practice (the next worker cards or queue adds named in live_check) shows the line in the queue log"
verify: live
verified: U
owns:
  - "tools/backlog/hygiene.py"
  - "tools/backlog/test_hygiene.py"
  - "tools/ci/check.sh"
  - "tools/ci/checkscope.py"
  - "tools/ci/test_checkscope.py"
  - ".github/workflows/hygiene-baseline.yml"
  - "docs/process/backlog-hygiene.md"
exclusive: []
result: "merged, not verified live: hygiene.py --check is a delta vs origin/main (clock metrics report-only off the worker host), committed baseline moved to the warn-only workflow hygiene-baseline.yml, check.sh scope filter (checkscope.py)"
evidence: "python3 -I tools/backlog/test_hygiene.py (18 tests, 13 fail with the delta disabled); python3 -I tools/ci/test_checkscope.py"
live_check: "the next 5 queue adds show no ratchet refusal from main drift; mergeq list shows hygiene-baseline as 'other workflow red', never a hold, when it is red"
partial: true
partial_reason: "the live box needs the next 5 queue adds after merge"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the ratchet was an exact committed baseline judged in main's ci workflow and not hermetic, so main drift and bot commits turned main red (process review R1 #2). Done when: the blocking gate is a delta against origin/main and the self-tests run only when the diff can change them (R1 #4b).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 hygiene.py --check is a delta against --vs (default origin/main); clock metrics report-only off the worker host; tests prove each blocking metric still fails
- [x] #2 check.sh runs self-tests and the generators env matrix only when the diff touches tools/, data/seeds, ui/tools, .github or lanes; tests of the filter
- [x] #3 committed-baseline comparison is the warn-only workflow hygiene-baseline.yml; docs/process/backlog-hygiene.md updated
- [ ] #4 LIVE: after merge, the next 5 queue adds show no ratchet refusal caused by main drift, and a hygiene-baseline run on main is not holding the queue
<!-- AC:END -->
