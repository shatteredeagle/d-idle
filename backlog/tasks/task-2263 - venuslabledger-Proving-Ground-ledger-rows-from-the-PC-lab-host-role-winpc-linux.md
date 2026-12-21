---
id: TASK-2263
title: 'venuslabledger: Proving Ground ledger rows from the PC lab (host role winpc-linux)'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-05T20:00:00Z'
updated_date: '2026-12-05T21:00:00Z'
labels:
  - ops
  - chore
  - lane-lab
  - parked
dependencies: []
priority: low
ordinal: 760300
card: "venuslabledger"
no_milestone: "ops request of 2026-12-05 (move lab work off the worker host)"
lane: parked
verified: U
owns:
  - "docs/research/venuslab-ledger-2026-12.md"
evidence: "none yet"
result: "none yet: follow-up of venuslab"
exclusive: []
contracts: []
controls: "TODO"
lane_note: "bclean-todo1 2026-12-20: parked. Follow-up of venuslab (2026-12-05); the Windows PC lab has had no d2lod run or tooling change since 2026-12-06 (last tools/labwin.sh commit 6515c43582, no probe since), and lab time goes to the earned runs on the existing hosts. Unpark when the owner or the coordinator brings the PC lab back into the night plan (question in docs/probes/backlog-cleanup-todo1-2026-12-20.md)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the PC lab results stay on the PC and are not ingested into the results ledger. Done when: the ledger accepts host role winpc-linux and a fetched job is ingested, never mixed into a Linux stability streak.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Ingest path decided and tried
<!-- AC:END -->
