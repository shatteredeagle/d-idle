---
id: TASK-75369
title: 'decisions1222: record the owner decisions of 2026-12-22'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-22T14:31:00Z'
labels:
  - docs
  - chore
  - lane-ship
dependencies: []
priority: medium
ordinal: 69226000
card: "decisions1222"
no_milestone: "docs only decision record"
branch: agent/decisions-1222
lane: next
verify: live
verified: offline
result: Docs only, not verified live. Owner decisions of 2026-12-22 a to h recorded; G1 title reworded; ADR 0020 status line; two PR body drafts (nothing posted).
live_check: "none needed, docs only"
allow-adr: true
owns:
  - "docs/decisions.md"
  - "docs/adr/0020-proving-ground-and-stat-skill-agency.md"
  - "release/gates.json"
  - "docs/process/gate-evidence-plan-2026-12-10.md"
  - "docs/upstream/pr-body-corrections-2026-12-22.md"
exclusive: []
contracts: []
evidence: "python3 -I tools/backlog/check.py; tools/preflight-local.sh; merge a34c206a9b of agent/decisions-1222 on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open; verified offline 2026-12-25 (verifysprint): docs-only; decisions.md, ADR 0020, release/gates.json, pr-body-corrections doc present on origin/main; merge a34c206a9b"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 decision lines a to f in docs/decisions.md
- [x] #2 G1 title reworded, ADR 0020 status line, PR body drafts
- [x] #3 Live check: none needed, docs only (live check)
<!-- AC:END -->
