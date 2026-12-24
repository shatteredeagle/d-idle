---
id: TASK-75419
title: 'cgdecision: codegraph kept as an optional read-only helper (decision card)'
status: Deferred
assignee:
  - user
created_date: '2026-12-22T18:32:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: low
ordinal: 69232000
card: "cgdecision"
no_milestone: "from docs/process/codegraph-verdict-2026-12-22.md (card codegraphdoc), coordinator 2026-12-22"
branch: agent/cgdecision
lane: parked
verified: U
lane_note: "duplicate job of TASK-75411 codegraphdoc (Verify, merge 3051845473): both are the keep-or-drop decision on the codegraph helper; 75411 is the survivor and carries the one owner question as its live_check. Parked by groomapply1224 (owner-approved grooming 2026-12-24, docs/research/backlog-groom-2026-12-24.md section 2); reopen only if the owner wants a separate decision card."
owns:
  - "docs/agents/codegraph.md"
exclusive: []
contracts: []
result: "card only: decision proposal, nothing decided or built; not verified live"
partial: true
partial_reason: "waits for the owner to say keep or drop; review by 2027-01-19"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Card only: no decisions.md edit. Full text and evidence: docs/process/codegraph-verdict-2026-12-22.md (branch agent/codegraphdoc), section Proposed decision card.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Owner says keep or drop codegraph as an optional read-only helper for lane sessions on the worker host (outside CI and credit-runner runs; tools/lanes and grep counts stay the authority); review by 2027-01-19
- [ ] #2 One real recorded lookup on a real card exists by the review date
- [ ] #3 The 71 s init figure is reproduced or struck from every doc
- [ ] #4 The codegraph daemon (outlives its session up to 5 minutes, not seen by agentreap) is handled by agentreap or documented in docs/agents/codegraph.md
<!-- AC:END -->
