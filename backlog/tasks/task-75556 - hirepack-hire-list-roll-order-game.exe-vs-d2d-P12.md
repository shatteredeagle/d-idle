---
id: TASK-75556
title: 'hirepack: hire list roll order, game.exe vs d2d (P12)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-23T14:34:00Z'
updated_date: '2026-12-23T16:01:00Z'
labels:
  - docs
  - research
  - lane-lab
dependencies: []
priority: medium
ordinal: 69304000
card: "hirepack"
no_milestone: "decomp lane, outside the coordinator queue"
branch: agent/hirepack
lane: next
verified: U
result: 'The rebuild-on-open claim is false (d2d keeps the list). One real order deviation, Asheara only: game.exe rolls her list at her first Trade click, d2d at the hire open; 51,000 of 102,000 emulator cases differ where a proxy-drawing vendor is opened between (game side V run, d2d side V read). PROOF incomplete, no PR candidate; not verified live.'
evidence: 'tools/agentrun.sh hirepack -- tools/emu/hp_run.sh 8500; tools/emu/hp_recs.py 7; tests/game/test_game.cpp run on the upstream build'
owns:
  - "docs/research/pr-hire-list-evidence-pack.md"
  - "tools/emu/hp_recs.py"
  - "tools/emu/hp_order.py"
  - "tools/emu/hp_run.sh"
  - "tools/emu/hp_compare.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: decomp-queue P12 says game.exe builds the hire list once and d2d on every open. Done when: the claim is decided with evidence and the pack states its PROOF status.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Decide whether the P12 hire list deviation is real and observable (V run / V read tags)
- [x] #2 Order oracle in tools/emu (hp_order.py) with counts
- [x] #3 Pack docs/research/pr-hire-list-evidence-pack.md with honest PROOF status and a lab card draft
<!-- AC:END -->
