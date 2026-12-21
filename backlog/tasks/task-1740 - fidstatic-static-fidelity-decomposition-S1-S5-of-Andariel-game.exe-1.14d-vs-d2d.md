---
id: TASK-1740
title: 'fidstatic: static fidelity decomposition S1-S5 of Andariel (game.exe 1.14d vs d2d)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-04T23:00:00Z'
updated_date: '2026-12-04T23:55:00Z'
labels:
  - docs
  - model-check
  - merged-not-verified
  - lane-lab
dependencies: []
priority: medium
ordinal: 735000
card: "fidstatic"
no_milestone: "follows boss-fidelity-2026-12-04"
branch: agent/fidstatic
owns:
  - "docs/research/boss-fidelity-static-2026-12-04.md"
  - "tools/emu/fids_rd.py"
  - "tools/emu/fids_anim.py"
  - "tools/emu/fids_modes_gen.py"
  - "tools/emu/fids_cycle.py"
controls: "no measurement made: read-only analysis; fixed inputs = Normal difficulty tables of the patched 1.14d stack, fork tip cbd04ef7b; nothing randomised; no instance, no slot, no cheat writes"
exclusive: []
contracts: []
result: "Five static items decomposed: no deviation found, three unknowns bounded (D1 spray unit mode SQ vs SC, D2 first poison tick, D3 her thinks while the hero is in town). G1 closed as a static rule, G2 closed for the rules, G3 half, G4 closed for regeneration (DamageRegen 0) and open for her activity in town. NO new V run (emulator not used); recipes R1 (Andariel mode-rate oracle, 567 cases written) and R2 (player-poison differential design) are written, not run. No PR candidate. [bclean-verify2 2026-12-20] Closed offline: static decomposition of Andariel (five items, no deviation found, three unknowns bounded); read-only research, no live check applies."
evidence: "docs/research/boss-fidelity-static-2026-12-04.md"
verified: "offline"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner approved the static fidelity items S1 to S5 of docs/research/boss-fidelity-2026-12-04.md section 5(a). Done when: docs/research/boss-fidelity-static-2026-12-04.md compares game.exe and d2d per item and says which of G1 to G4 close.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 S1 to S5 compared with function addresses, tags and deviation rows
- [x] #2 doc states which of G1 to G4 are closed
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
