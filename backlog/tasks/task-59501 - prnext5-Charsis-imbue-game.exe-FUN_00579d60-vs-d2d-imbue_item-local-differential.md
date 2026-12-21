---
id: TASK-59501
title: "prnext5: Charsi's imbue, game.exe FUN_00579d60 vs d2d imbue_item (local differential)"
status: Done
assignee:
  - credit-runner
created_date: '2026-12-11T14:33:00Z'
updated_date: '2026-12-15T20:58:00Z'
labels:
  - d2d
  - research
  - lane-lab
milestone: m-18
dependencies: []
priority: medium
ordinal: 58401000
card: "prnext5"
branch: agent/prnext5
lane: next
verified: offline
evidence: "docs/probes/imbue-verification-2026-12-11.md; docs/upstream/pack-inventory-2026-12-17.md"
result: "closed: verification PASS WITH CHANGES (docs/probes/imbue-verification-2026-12-11.md); PR merged upstream (#1055, docs/upstream/pack-inventory-2026-12-17.md)."
owns:
  - "docs/research/prnext5-imbue-2026-12-11.md"
  - "docs/upstream/drafts/imbue-*"
  - "tools/emu/pn5_*"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the bot imbues a weapon or body armor in Act 1 and d2d's imbue was written from a read only. Done when: game.exe's imbue handler is run from its entry against d2d and the verdict (a deviation with a before/after count, or none) is written in docs/research/prnext5-imbue-2026-12-11.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 differential run, verdict recorded
<!-- AC:END -->

Backlog cleanup 2026-12-20 (bclean-verify5): Verify to Done (offline). closed: verification PASS WITH CHANGES (docs/probes/imbue-verification-2026-12-11.md); PR merged upstream (#1055, docs/upstream/pack-inventory-2026-12-17.md).
