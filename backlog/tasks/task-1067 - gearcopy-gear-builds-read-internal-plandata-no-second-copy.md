---
id: TASK-1067
title: 'gearcopy: gear builds read internal/plandata, no second copy'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-27T21:30:00Z'
updated_date: '2026-11-27T22:46:00Z'
labels:
  - bot
  - chore
milestone: m-21
dependencies: []
priority: medium
ordinal: 514000
card: "gearcopy"
lane: next
owns:
  - "internal/gear"
  - "docs/gear.md"
result: "Offline only, not verified live. Gear scoring now reads the plan tables from internal/plandata; the 15 copies under internal/gear/builds (which had drifted from the SME-reviewed tables) are deleted."
exclusive: []
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 internal/gear/builds removed; gear.BuildJSON reads plandata
- [x] #2 Test fails if a copy returns or the build list drifts from plandata
<!-- AC:END -->
