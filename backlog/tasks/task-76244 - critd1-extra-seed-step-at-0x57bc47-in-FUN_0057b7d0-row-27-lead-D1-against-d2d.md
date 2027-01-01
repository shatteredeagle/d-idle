---
id: TASK-76244
title: 'critd1: extra seed step at 0x57bc47 in FUN_0057b7d0 (row 27 lead D1) against d2d'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-31T19:36:00Z'
labels:
  - docs
  - research
  - lane-decomp
dependencies: []
priority: medium
ordinal: 69550000
card: "critd1"
serves: "upstream"
no_milestone: "decomp lane docs, no milestone"
branch: agent/critd1
lane: next
verified: U
result: "Finding, unproven: d2d upstream main (e661326e2, whole tree) has no step matching game.exe's rand(1) at 0x57bc47; no run of FUN_0057b7d0 counts seed steps; oracle plan for lane-lab written; hash parity only, no PR candidate. Not verified live, docs only."
evidence: "git grep of upstream/main (c625b2b11) and a tarball grep of e661326e2; docs grep for 0x57bc47; tools/preflight-local.sh"
owns:
  - "docs/research/monster-record-seedstep-d1-trace.md"
exclusive: []
contracts: []
updated_date: '2026-12-31 21:10'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
docs/decomp-queue.md row 27 lead D1; trace docs/research/decomp-row27-trace.md. Docs only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 d2d side searched in full for the rand(1) seed step in monster record builds (file:line or absent), every claim tagged V/D/S/I/U
- [x] #2 Verdict finding / PR candidate / clean, with an oracle plan for lane-lab if a differential is needed
- [x] #3 preflight clean
<!-- AC:END -->
