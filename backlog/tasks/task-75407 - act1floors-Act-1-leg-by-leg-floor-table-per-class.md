---
id: TASK-75407
title: 'act1floors: Act 1 leg-by-leg floor table per class'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-22T18:23:00Z'
updated_date: '2026-12-22T19:18:00Z'
labels:
  - docs
  - probe
  - lane-bot
dependencies: []
priority: medium
ordinal: 69232000
card: "act1floors"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/act1floors
lane: next
epic: epic-act1
verify: live
verified: offline
result: "Doc docs/probes/act1-floors-2026-12-22.md: leg x class floor table (Paladin, Sorceress, Necromancer, family rows), potion floors, 8 gaps as proposed cards; docs only, not verified live"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "none: docs and data audit only, nothing ran; floors are not exercised live"
controls: "docs only; nothing ran; the Sorceress Andariel gate row stays none by owner decision"
owns:
  - "docs/probes/act1-floors-2026-12-22.md"
exclusive: []
contracts: []
evidence: "read-only audit of plandata, task/gate.go, route.go, env tuning, boss encounters, supply profiles; nothing ran; verified offline 2026-12-25 (verifysprint): docs-only audit; docs/probes/act1-floors-2026-12-22.md present, merge 190b601dd6"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TASK-936 box 5 wants readiness and danger floors for every dangerous Act 1 leg. Done when: a doc lists the floor per leg and class with sources and tags, potion floors, and gaps as proposed cards (not filed). Sorceress Andariel gate stays none (slgate-none).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/probes/act1-floors-2026-12-22.md has the leg x class floor table with file:line sources and V/S/U tags
- [x] #2 Potion floors and a GAPS list (each gap a proposed card with lane, owns, CFG) are in the doc; Sorceress gate is recorded as none by owner decision
- [x] #3 Live check: none: docs and data audit only, nothing ran; floors are not exercised live (live check)
<!-- AC:END -->
