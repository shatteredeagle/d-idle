---
id: TASK-1169
title: 'userlook: dismiss user-look conditions, synthetic proof is enough'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T00:05:00Z'
updated_date: '2026-11-29T00:30:00Z'
labels:
  - docs
  - chore
milestone: m-9
dependencies: []
priority: medium
ordinal: 556000
card: "userlook"
lane: next
ship: on
evidence: "docs only: tools/darklaunch/check.py and contracts check stay green"
owns:
  - "docs/probes/userlook-sweep-2026-11-28.md"
  - "data/darklaunch"
  - "docs/adr/0031-synthetic-proof-over-user-look.md"
  - "docs/decisions.md"
  - "docs/adr/README.md"
  - "docs/process/dark-launch.md"
allow-adr: true
exclusive: []
contracts: []
result: "Sweep of all 43 ledger rows; 6 open dark rows rewritten (no owner go or user look), closed rows listed only; ADR 0031 plus decisions and dark-launch lines. Not verified live (docs only)."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Sweep table written
- [x] #2 Open dark rows rewritten
- [x] #3 ADR, decisions line, dark-launch line added
<!-- AC:END -->
