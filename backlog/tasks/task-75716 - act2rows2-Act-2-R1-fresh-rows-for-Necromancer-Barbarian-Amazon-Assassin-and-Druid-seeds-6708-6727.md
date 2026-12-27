---
id: TASK-75716
title: >-
  act2rows2: Act 2 R1 fresh rows for Necromancer, Barbarian, Amazon, Assassin
  and Druid, seeds 6708-6727
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-24T02:30:00Z'
updated_date: '2026-12-24T02:58:00Z'
labels:
  - bot
  - drill
  - lane-lab
dependencies: []
priority: high
ordinal: 69347000
card: "act2rows2"
no_milestone: "board work, plan act2-verification-plan-2026-12-23"
branch: agent/act2rows2
lane: parked
lane_note: "owner 2026-12-26 (popup): outcome not measured: reopen when a recipe night or door bench measures its metric (live_check) within the ten-card outcome cap"
verify: live
verified: offline
result: five rows act2v.{necromancer,barbarian,amazon,assassin,druid}.r1.fresh added (seeds 6708-6727, SL start builds, Earned, grace 1800, 6000 vmin, 900 wall min as the sorceress row), seeds registered, golden regenerated (5 rows); offline only, not run live
live_check: "scenario validate plus first R1 arm per class started by lane-lab"
started: 2026-12-23
controls: "free: scenario data rows only, nothing measured here; the arms run in lane-lab, which fills the variable-control lines then"
owns:
  - "tools/provingground/scenarios/act2verify.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-banked.tsv"
  - "data/seeds/heldout.d/act2verify.json"
exclusive: []
contracts: []
evidence: go run ./cmd/d2scenario validate (ok 446 scenarios); setup-golden -write; go test -short -p 1 ./cmd/d2scenario ./internal/scenario ok
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Plan docs/research/act2-verification-plan-2026-12-23.md section 6 table and plan row 3 (act2vrows-b). Copy the shape of act2v.sorceress.r1.fresh from card 75582 (set_any quest_bits 0x8001 + boss_killed Radament, expect_label Earned, banked hero_profile, SL Start build per class). Seeds: necromancer 6708-6711, barbarian 6712-6715, amazon 6716-6719, assassin 6720-6723, druid 6724-6727. Done when: scenario validate ok, hash and golden regenerated, seeds registered.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Rows act2v.<class>.r1.fresh for the five classes with seeds 6708-6727 registered and validated
- [ ] #2 Live check: scenario validate plus first R1 arm per class started by lane-lab (live check)
<!-- AC:END -->
