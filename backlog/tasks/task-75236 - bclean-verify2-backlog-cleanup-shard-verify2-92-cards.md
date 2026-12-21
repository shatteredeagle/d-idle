---
id: TASK-75236
title: 'bclean-verify2: backlog cleanup shard verify2 (92 cards)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-20T23:42:00Z'
updated_date: '2026-12-21T02:01:00Z'
labels:
  - docs
  - chore
  - lane-lab
milestone: m-14
dependencies: []
priority: medium
ordinal: 69104000
card: "bcleanverify2"
branch: agent/bclean-verify2
lane: next
verified: offline
result: "All 92 cards of shard verify2 examined: 43 Done (live evidence), 12 Done (offline, nothing to run), 11 Deferred (Act 2 cheated drills, third classes, Act 3-5, dark-launch row), 26 kept in Verify with a live_check (2 with needs-triage: TASK-1143, TASK-1608). Table in docs/probes/backlog-cleanup-verify2-2026-12-20.md. Not verified live by this card (bookkeeping only)."
evidence: "docs/probes/backlog-cleanup-verify2-2026-12-20.md; python3 -I tools/backlog/check.py clean; go run ./cmd/leakcheck -mode fail"
owns:
  - "backlog/tasks/"
  - "docs/probes/backlog-cleanup-verify2-2026-12-20.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Examine all 92 Verify cards of shard verify2 and record a decision for each (Done with evidence, Deferred with unfreeze condition, or Verify kept with a precise live_check).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Every card of the shard examined with a recorded outcome
<!-- AC:END -->
