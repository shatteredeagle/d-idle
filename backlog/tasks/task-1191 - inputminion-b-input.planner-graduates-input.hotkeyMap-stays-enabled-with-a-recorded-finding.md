---
id: TASK-1191
title: >-
  inputminion-b: input.planner graduates, input.hotkeyMap stays enabled with a
  recorded finding
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T02:27:00Z'
updated_date: '2026-11-29T16:51:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
milestone: m-9
dependencies: []
priority: medium
ordinal: 565000
card: "inputminion-b"
lane: next
ship: on
evidence: "TestPlannerSelectsPerClass (Paladin right hand Might, Sorceress left hand Fire Bolt: select verb, read-back, no clicks); pal2 sandbox minute lines input=verb/key/click show key 800-1000, click 0, verb 7-10"
owns:
  - "internal/d2dcombat/rig.go"
  - "cmd/d2bot/invverbs.go"
  - "internal/env/tuning_input.go"
  - "internal/combat/plannerclass_test.go"
  - "data/darklaunch/input.planner.json"
  - "data/darklaunch/input.hotkeyMap.json"
exclusive: []
contracts: []
result: "input.planner graduated (always on, knob retired) on synthetic proof: select-verb tests on Paladin and Sorceress plus pal2 minute lines (key 800-1000, click 0). input.hotkeyMap NOT retired (key tier runs) and NOT graduated: the map fails to apply on pal2 (skill Attack not known), fix then live read-back; row stays enabled. Not verified live."
knob:
  - "input.planner"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 input.planner: unconditional on, knob removed, RetiredKnobs, ledger default-on, knobs.md regenerated
- [x] #2 input.hotkeyMap: decision recorded with the pal2 evidence (key tier runs so no retirement; map not applied: Attack not known)
<!-- AC:END -->
