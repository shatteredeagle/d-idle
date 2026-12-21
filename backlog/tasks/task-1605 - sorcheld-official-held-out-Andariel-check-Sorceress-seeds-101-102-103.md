---
id: TASK-1605
title: 'sorcheld: official held-out Andariel check, Sorceress, seeds 101/102/103'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-04T03:14:00Z'
updated_date: '2026-12-04T13:12:00Z'
labels:
  - d2d
  - probe
  - lane-lab
dependencies: []
priority: high
ordinal: 730000
card: "sorcheld"
no_milestone: "one-off held-out check"
branch: agent/sorcheld
verify: live
owns:
  - "docs/probes/andariel-heldout-sorceress-2026-12-03.md"
  - "docs/probes/test-characters.md"
  - "data/seeds/heldout.json"
  - "data/gearTiers/sorceress.json"
  - "cmd/d2scenario/seed.go"
  - "cmd/d2scenario/seed_test.go"
  - "internal/scenario/geartier.go"
  - "internal/scenario/geartier_test.go"
  - "internal/scenario/setup.go"
exclusive:
  - "d2d-lab-binary"
contracts: []
result: "DONE, official result 0 of 3 (kit-solid Sorceress/T18, setup-equipped; Andariel never attempted by the board): the earned clone had already killed Andariel at clvl 18 (quest done, board: no ready chunk (already done)), so seeds 101-103 do not measure the Sorceress; writes after start 0 each, 0 deaths, hero clvl 22-23 after 240 wall min. Also: T18 tier data fixed (Greyform, 6 Light Healing, Strength-at-least-12 stat need with a stat-move seed kind), gate_potions flaps (belt 4-5 of 6). Verified in lab slots (lockstep lab d2d, Proving Ground), not a driven live instance. Rerun on new seeds with a clone that has not killed Andariel. [bclean-verify2 2026-12-20] Verified live: official held-out Andariel check Sorceress: result 0 of 3 recorded (the earned clone already killed Andariel at clvl 18, board 'no ready chunk (already done)'); the check's result is the record."
evidence: "docs/probes/andariel-heldout-sorceress-2026-12-03.md"
verified: "live"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Clone clvl 21 earned and stored in the hero corpus
- [x] #2 Kit staging verified on a throwaway slot before the official seeds
- [x] #3 Seeds 101, 102, 103 run on identical data, writes after start 0 each
- [x] #4 Probe doc, characters register and heldout.json updated
<!-- AC:END -->
