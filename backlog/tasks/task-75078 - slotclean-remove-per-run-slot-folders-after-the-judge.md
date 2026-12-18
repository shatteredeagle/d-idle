---
id: TASK-75078
title: 'slotclean: remove per-run slot folders after the judge'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-18T16:41:00Z'
labels:
  - bot
  - chore
  - lane-lab
milestone: m-23
dependencies: []
priority: medium
ordinal: 69026000
card: "slotclean"
branch: agent/slotclean
lane: next
verified: U
owns:
  - "tools/provingground/andyrecert.sh"
  - "tools/provingground/andyrecert_drain_test.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From review E (docs/probes/fable-review-fblab-2026-12-18.md, V): 19 GB of pg-pg-* slot folders are never removed; root disk 97-98%. After the judge line and after compress_run (andyzst, merged) succeeded, remove the run's slot folder (the pg-pg-* directory it created) only when the manifest and results.json exist and nothing in it is open; a dry-run verb for old nights like 'compress DIR' (dry by default, never run it for real in the card); drain test with fake folders; never touch a run in flight. Evidence and ledgers stay.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 slot folder removed after judge and compress, dry verb for old nights, drain test
<!-- AC:END -->
