---
id: TASK-75972
title: >-
  g1decision: amend decisions.md line 273 (G1 older evidence stays valid unless
  signs)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-27T15:54:00Z'
updated_date: '2026-12-27T16:27:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: low
ordinal: 69439000
allow-adr: true
result: "docs only, line 273 of docs/decisions.md amended in place; not a live item"
evidence: "git diff origin/main: one line changed in docs/decisions.md; tools/preflight-local.sh clean"
card: "g1decision"
no_milestone: "docs only"
branch: agent/g1decision
lane: next
verified: U
owns:
  - "docs/decisions.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner order 2026-12-27 via coordinator brief naming docs/decisions.md (allow-adr). Replaces only the one-attempt/never-count clause.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/decisions.md line 273 amended in place per the owner order 2026-12-27; no other line changed
<!-- AC:END -->
