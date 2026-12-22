---
id: TASK-75356
title: 'litwide: extend the class and skill literal ratchet to bot, town, loot, merc and resource'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-22T13:57:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69215000
card: "litwide"
no_milestone: "Fable gap closure 2026-12-22 (owner order: every review recommendation implemented); tracker TASK-75278"
branch: agent/litwide
lane: next
verified: U
owns:
  - "tools/ci/literalcount.py"
  - "tools/ci/literalcount-baseline.json"
  - "tools/ci/test_literalcount.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Project review Q2-2 (TASK-75027): builds are data; class and skill literals exist outside the two ratcheted packages (list in docs/probes/project-review-2026-12-18.md Q2-2). No Go change; the baseline only stops growth.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 PKGS of tools/ci/literalcount.py lists internal/bot, internal/town, internal/loot, internal/merc and internal/resource besides combat and power, with today's counts as the committed baseline
- [ ] #2 tools/ci/test_literalcount.py covers a new literal in one of the added packages failing the ratchet
- [ ] #3 python3 -I tools/ci/literalcount.py passes on main
<!-- AC:END -->
