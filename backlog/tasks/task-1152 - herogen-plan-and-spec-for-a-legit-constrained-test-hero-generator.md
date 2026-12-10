---
id: TASK-1152
title: 'herogen: plan and spec for a legit-constrained test-hero generator'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-28T16:43:00Z'
updated_date: '2026-11-28T16:59:00Z'
labels:
  - docs
  - research
milestone: m-11
dependencies: []
priority: medium
ordinal: 545000
card: "herogen"
lane: next
owns:
  - "docs/design/legit-hero-generator-2026-11-28.md"
exclusive: []
contracts: []
result: "Design doc written (docs/design/legit-hero-generator-2026-11-28.md): rule catalogue with V/S/U status, internal/legit API, modes, item scope, tests, risks, six cards, reproducibility spec, ten corrections. Docs only, nothing built, not verified live. No build-specific code; rules read class data from the tables."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Owner request 2026-11-28: review the character-generation discussion and write a plan and spec. Done when the doc is committed. Consumer: legitcore (proposed in the doc, section 7).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 design doc with rule catalogue, architecture, modes, item scope, tests, risks, milestones, reproducibility spec
- [x] #2 corrections to earlier docs listed
- [x] #3 leakcheck and backlog check pass
<!-- AC:END -->
