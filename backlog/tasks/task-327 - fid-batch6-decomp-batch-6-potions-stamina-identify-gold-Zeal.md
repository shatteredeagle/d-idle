---
id: TASK-327
title: 'fid-batch6: decomp batch 6 potions, stamina, identify, gold, Zeal'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-11T19:21:00Z'
updated_date: '2026-11-11T20:24:00Z'
labels:
  - d2d
  - oracle
  - d2d-combat
  - fidelity
milestone: m-25
dependencies: []
priority: medium
ordinal: 221000
card: "fid-batch6"
owns:
  - "docs/probes/fid/batch6.md"
  - "docs/probes/fid/fid-potions.md"
  - "docs/probes/fid/fid-stamina.md"
  - "docs/probes/fid/fid-identify.md"
  - "docs/probes/fid/fid-gold.md"
  - "docs/probes/fid/fid-zeal.md"
  - "tools/emu/d10_*"
exclusive: []
contracts: []
result: "Five card docs and batch6.md; V run oracles d10_stam (80,000 cases, 0 mismatch), d10_pot (40,000 cases, 0 mismatch), d10_roll (Zeal rollback, 63 cases). One deviation (Zeal strike spacing), game side V run; no PR candidate. Offline, not verified live (2026-11-11, agent decomp10)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: L

Why: batch 5 left potions, stamina, identify, gold and Zeal open. Done when: the docs and d10 tools merge.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 five card docs and batch6.md with deviations table
- [x] #2 oracle scripts d10_* run on the worker host
- [x] #3 queued for merge
<!-- AC:END -->
