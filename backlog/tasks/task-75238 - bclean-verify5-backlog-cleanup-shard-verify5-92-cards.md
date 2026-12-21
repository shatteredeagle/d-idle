---
id: TASK-75238
title: 'bclean-verify5: backlog cleanup shard verify5 (92 cards)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-20T23:44:00Z'
updated_date: '2026-12-21T00:44:00Z'
labels:
  - docs
  - chore
  - lane-lab
milestone: m-14
dependencies: []
priority: medium
ordinal: 69104000
card: "bcleanverify5"
branch: agent/bclean-verify5
lane: next
result: "92 of 92 cards examined: 53 Done (offline tests or records, upstream-merged decomp candidates, live records for winsmoke, updrun, playcap), 23 stay Verify with a precise live_check, 16 Deferred behind the Act 3-5 and Barbarian freezes. Table in docs/probes/backlog-cleanup-verify5-2026-12-20.md. No live run made."
evidence: "docs/probes/backlog-cleanup-verify5-2026-12-20.md; python3 -I tools/backlog/check.py clean"
verified: offline
owns:
  - "backlog/tasks/"
  - "docs/probes/backlog-cleanup-verify5-2026-12-20.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: 92 Verify cards of shard verify5 needed an honest status. Done when: each card has a recorded outcome in docs/probes/backlog-cleanup-verify5-2026-12-20.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Every card of the shard examined with a recorded outcome
<!-- AC:END -->
