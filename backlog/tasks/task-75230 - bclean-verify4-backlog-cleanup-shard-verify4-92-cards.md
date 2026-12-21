---
id: TASK-75230
title: 'bclean-verify4: backlog cleanup shard verify4 (92 cards)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-20T23:37:00Z'
updated_date: '2026-12-20T23:53:00Z'
labels:
  - docs
  - chore
  - lane-lab
milestone: m-14
dependencies: []
priority: medium
ordinal: 69104000
card: "bcleanverify4"
branch: agent/board-1220o
lane: next
fixes: main-red
verified: offline
result: "92 Verify cards examined: 67 Done (12 verified live from Earned runs 6140 and 3007 or real bundle runs, 4 of them obsolete, 55 offline), 24 kept in Verify with a live_check line (1 needs-triage: TASK-8330), 1 Deferred (TASK-21700). Table in docs/probes/backlog-cleanup-verify4-2026-12-20.md. Verified offline: log reads and a headless page-check run, no game started."
evidence: "zstd -dc of the bot logs of Earned runs 6140 and 3007 (grep per card); tools/uishots/pagechecks.sh (124 ok, 4 FAIL fightcheck) plus the Paladin setup/tree/vault checks (40 ok); python3 -I tools/backlog/check.py 0 findings"
owns:
  - "backlog/tasks/"
  - "docs/probes/backlog-cleanup-verify4-2026-12-20.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Examine every Verify card of shard verify4 and record Done, obsolete, or a precise live_check.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Every card of the shard examined with a recorded outcome
<!-- AC:END -->
