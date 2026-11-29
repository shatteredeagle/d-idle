---
id: TASK-1209
title: 'forkintegrate: one fork integration branch didle/integrate-20261129 (rebase line + atomic save + item generator fixes + cube make)'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-11-29T05:33:00Z'
labels:
  - d2d
  - chore
  - d2d-items
  - fidelity
dependencies: []
priority: high
ordinal: 570000
card: "forkintegrate"
lane: now
ship: on
evidence: drops.py igo / cube (game.exe in the emulator) vs drop-dump igo / cube on the integration build, every line equal; fork unit and verb tests pass; bot d2dctl vault and caps on a headless slot
owns:
  - "docs/probes/fork-integration-2026-11-29.md"
exclusive:
  - "fork-branch:didle/integrate-20261129"
  - "d2d-lab-binary"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: L

The day's generator fixes (itemgen-rare, -cubemods, -upgrade, -fix3) and the cube make verb (forkcube) sit on side branches off an old fork base, while the sandboxes run the devp30 line with the atomic save. User approved switching to the rebased line (2026-11-28). Done when one branch carries all of it, equality re-proved, built, and the bot side checked; rollout is the coordinator's.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 fork branch didle/integrate-20261129 from didle/rebase-20261128 with the atomic-save patch and the vault verbs and caps, pushed to the private remote the same day
- [ ] #2 item generator fixes G0b, G1, G2, G3, G4, G5b and the cube make verb ported onto the rebased generator
- [ ] #3 equality re-proved on the integration build: rare 14x10000, magic 6x5000, unique/set 12x3000, 7 socket rows, 36 crafted rows x4 bands, 8 forced rows, upgrade 1400/1400
- [ ] #4 fork unit tests and verb tests pass (test_cube, test_cube_make, test_drops, test_rules, smoke_d2d, save_atomic_d2d, the nine regression verb tests)
- [ ] #5 d2d built at nice 19 under a new name with a provenance txt; no binary overwritten; no sandbox or container touched
- [ ] #6 bot d2dctl vault verbs and caps verified with the fake and in a headless d2d slot (no save)
<!-- AC:END -->
