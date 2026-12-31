---
id: TASK-76247
title: 'mipct: MonItemPercent in the drop path against d2d (gap: not read)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-31T20:07:00Z'
labels:
  - docs
  - research
  - lane-decomp
dependencies: []
priority: medium
ordinal: 69551000
card: "mipct"
serves: "upstream"
no_milestone: "decomp lane docs, no milestone"
branch: agent/mipct
lane: next
verified: U
result: "clean: game.exe never reads MonItemPercent (S upstream proof), d2d does not either; riskmap row mislabeled; no PR candidate. Docs only, not verified live."
evidence: "read-only grep of the upstream main tarball plus upstream proof docs; docs/research/monitempercent-trace.md"
owns:
  - "docs/research/monitempercent-trace.md"
exclusive: []
contracts: []
updated_date: '2026-12-31 21:35'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
docs/research/d2d-fidelity-riskmap.md todo 'MonItemPercent not read' (drops). Docs only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 game.exe use of MonItemPercent (and the surrounding drop chain it gates) named with addresses; d2d side read with file:line; every claim tagged V/D/S/I/U
- [x] #2 Verdict finding / PR candidate / clean, with the bot effect (drops, potions, gold) and a lab/oracle plan if a differential is needed
- [x] #3 preflight clean
<!-- AC:END -->
