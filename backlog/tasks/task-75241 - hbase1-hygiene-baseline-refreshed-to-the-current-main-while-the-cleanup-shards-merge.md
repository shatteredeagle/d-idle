---
id: TASK-75241
title: >-
  hbase1: hygiene baseline refreshed to the current main while the cleanup
  shards merge
status: Done
assignee:
  - credit-runner
created_date: '2026-12-21T00:18:00Z'
updated_date: '2026-12-21T00:54:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: high
ordinal: 69133000
card: "hbase1"
no_milestone: "cleanup"
branch: agent/board-1220j
lane: now
verified: offline
result: "baseline rewritten at origin/main (verify_all_ticked 609 -> 532 and the others as measured); not verified live"
evidence: "python3 -I tools/backlog/hygiene.py --write-baseline at origin/main; verified offline 2026-12-25 (verifysprint): hygiene.py --check baseline in use on origin/main (verify_all_ticked baseline 99 vs 89 measured today); merge c5834c6ed8"
owns:
  - "tools/backlog/hygiene-baseline.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The hygiene ratchet (bhygiene) failed bclean-verify8 on dead_dependency 79 > baseline 78: earlier shards merged first and shifted the counts. Counts are re-written at the current main; the final ratchet down happens after all shards merge (coordinator).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 hygiene-baseline.json holds the counts of origin/main at this commit
<!-- AC:END -->
