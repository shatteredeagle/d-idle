---
id: TASK-1161
title: 'legitplan: CHEATED constrained provenance tag in herokit'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-28T21:05:00Z'
updated_date: '2026-11-29T16:51:00Z'
labels:
  - bot
  - feature
milestone: m-11
dependencies: []
priority: medium
ordinal: 550000
card: "legitplan"
lane: next
ship: on
evidence: herokit.py validate tags
owns:
  - "tools/hero-kit/"
  - "docs/process/test-heroes.md"
exclusive: []
contracts: []
result: "herokit.py validate tags a created hero with no IMPOSSIBLE and no errors as CHEATED constrained (plus CHEATED); tests and docs/process/test-heroes.md updated; mechanics only, offline, template-level check (the built save still needs save check --legit)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 herokit tags a created hero that passes save check --legit with no IMPOSSIBLE as CHEATED constrained
- [x] #2 docs/process/test-heroes.md says it, mechanics only
- [x] #3 herokit tests cover it
<!-- AC:END -->
