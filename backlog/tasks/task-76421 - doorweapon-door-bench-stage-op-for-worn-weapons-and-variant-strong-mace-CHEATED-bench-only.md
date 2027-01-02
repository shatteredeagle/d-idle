---
id: TASK-76421
title: 'doorweapon: door bench stage op for worn weapons and variant strong-mace (CHEATED, bench-only)'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-02T16:56:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: high
ordinal: 69611000
card: "doorweapon"
serves: "evidence"
no_milestone: "lab experiment, coordinator 2027-01-02: is damage the lever at Andariel (doorbarb5)"
branch: agent/doorweapon
lane: now
verify: live
verify_by:
  - "unit-only"
verified: U
result: "verified offline, not live: DoorStage.items (worn at the door via Pre.Worn), variant strong-mace (Barbarian, two q4 mst worn rhand+lhand, CHEATED bench-only); unit and fake-runner tests pass; codes mst/mac/fla UNVERIFIED (no item table in repo, MPQ absent); lane-lab live run pending"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "doorbench.sh plan --keys bar-earned-before-andariel-129566=Barbarian --variants strong-mace --seeds 2 lists 2 jobs; go test -p 1 ./internal/scenario passes; lane-lab runs the arm afterwards"
started: 2027-01-02
owns:
  - "internal/scenario/doorbench.go"
  - "internal/scenario/doorbench_test.go"
  - "data/doorbench/variants.json"
  - "tools/provingground/doorbench_test.sh"
  - "internal/scenario/earned.go"
  - "internal/scenario/setup.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: doorbarb5 baseline on the att5 earned clvl 18 Barbarian door saves kills 1 of 30 (15 VOID). The coordinator wants to know whether damage is the lever: stage a realistic good weapon pair at the door and compare with baseline on the same keys and seeds 7500-7509. d2-sme (read-only advice, UNSURE on numbers): the build sololeveling_barbarian_start uses Mace Mastery, so maces not swords; Double Swing needs two one-handers; stats at clvl 18 are Str 61 Dex 35 Vit 64; item codes mac/fla/mst UNVERIFIED (only hax confirmed in barbdualdrill.json); debug give takes quality only, so mods are random, which is fine because the variant is CHEATED and bench-only. Dual-wield equip path: docs/sme Open Question 1 unconfirmed, so stage both as worn, not in the pack. Knob freeze: no new knob; the new DoorStage field is a scenario field, not a knob. Done when: the variant applies, tests pass, and lane-lab can plan it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 DoorStage gains an items field (list of {code, slot, quality}) that maps onto the Pre worn-item setup used by tools/provingground/scenarios/barbdualdrill.json (rhand/lhand); no new knob; the row provenance and ledger reason say BENCH-ONLY CHEATED
- [x] #2 data/doorbench/variants.json gets variant strong-mace (classes Barbarian, seed_block baseline): two magic (quality 4) Morning Stars (code mst; verify code and Str requirement 36 against the data tables and the build's Str 61 / Dex 35; if mst is wrong use mac or fla and say why) worn rhand and lhand, stage only, note says mechanics only, never evidence for tuning
- [x] #3 Go test for Apply with the new variant on the Barbarian row (two classes: Barbarian row and one other class refusing or accepting per Classes), doorbench_test.sh green, go vet ./internal/scenario, gofmt
- [ ] #4 Live check: doorbench.sh plan --keys bar-earned-before-andariel-129566=Barbarian --variants strong-mace --seeds 2 lists 2 jobs; go test -p 1 ./internal/scenario passes; lane-lab runs the arm afterwards (live check)
<!-- AC:END -->
