---
id: TASK-75795
title: 'act2fam-cells: oracle cells for six untested Act 2 monster families'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-25T17:08:00Z'
labels:
  - d2d
  - oracle
  - lane-lab
  - fidelity
milestone: m-25
dependencies:
  - TASK-75794
priority: medium
ordinal: 69383000
card: "act2fam-cells"
branch: agent/labcards
lane: next
verified: U
owns:
  - "tools/emu/act2fam_cells.py"
  - "tools/emu/act2fam_cells.sh"
exclusive: []
contracts: []
result: "not started: card only"
partial: true
partial_reason: "card only, no worker briefed yet; the boxes are the work"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: docs/research/act2-monster-fidelity-2026-12-04.md rows A7, A9, A12, A14, A15, A16 are UNTESTED (the family's own mechanic never ran; the thinks are 0 differ); the desert part (act2-monster-fidelity-a-desert-2026-12-05.md D5, D6, D7, D10, D12) and the late part (c-late C5, C14) name the same pieces. Lane note: tools/emu/ is lab; no workers, a worker is briefed per card by the coordinator; oracle runs only at worker-host load below 33, no game instance. Size: about 2 worker sessions (three families each). Done when: every family box is ticked with a verdict or an honest NOT RUN reason.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Sand Leaper (A7 / D7): leap landing spot gate, knockback 10 vs 5, get-hit replaced by a think: cell built, game.exe vs d2d, counts in result
- [ ] #2 Scarab (A9 / D10): Jab S1 hit and rally reach to the pack leader within 19: cell built, counts in result
- [ ] #3 Sand Maggot (A12 / D5, C14): lay, burrow and hatch loop and spit flight: cell built, counts in result
- [ ] #4 Greater Mummy (A14 / D12, C5): corpse search reach (FUN_005f2a00), raise delay and links, usable-gate line test: cell built, counts in result
- [ ] #5 Claw Viper (A15 / D6): charge gate (mask 0xc01) and charge hit (FUN_005cf900): cell built, counts in result
- [ ] #6 Desert Wing (A16): flight modes S2 to S4 and hit-while-aloft: cell built, counts in result
- [ ] #7 Each family reports MATCH, DEVIATES (with a deviation id) or NOT RUN; run at worker-host load below 33, no game instance; every offset claim tagged V/S/U
<!-- AC:END -->
