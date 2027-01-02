---
id: TASK-76300
title: 'chickenpct: chicken threshold follows SoloLeveling (owner Q15), as class-profile data'
status: Verify
assignee:
  - credit-runner
created_date: '2027-01-01T19:29:00Z'
labels:
  - bot
  - bug
  - lane-hero
dependencies: []
priority: medium
ordinal: 69564000
card: "chickenpct"
serves: "evidence"
no_milestone: "owner decision 2027-01-02 Q15"
branch: agent/chickenpct
lane: next
verified: U
owns:
  - "internal/combat/classdata/profiles.json"
  - "internal/combat/drinkrule.go"
  - "internal/combat/drinkrule_test.go"
  - "docs/knobs.md"
  - "internal/env/tuning_combat.go"
  - "docs/chickenpct.md"
  - "internal/combat/chickenpct_test.go"
  - "internal/combat/packdrink_test.go"
  - "internal/combat/sim_test.go"
  - "internal/combat/castguard_test.go"
  - "internal/combat/crowd_test.go"
  - "internal/combat/pure_test.go"
  - "internal/combat/safety_test.go"
  - "internal/combat/softleave_test.go"
  - "internal/combat/bandhealth_test.go"
exclusive: []
contracts: []
result: "SoloLeveling LifeChicken softcore 10 (hardcore 60), all classes; global defaults combat.chickenPct 25 -> 10 and chickenHellPct 30 -> 10 (no per-class data, owner knob freeze). config_hash moves (not bumped here). Merged, not verified live."
evidence: "go test -p 1 ./internal/combat ./internal/env ./tools/knobdump (chickenpct_test.go); docs/chickenpct.md"
verify_by: [live-arm]
live_check: "earned run: chicken exits and deaths at line 10 versus 25"
updated_date: '2027-01-02 02:58'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner 2027-01-02 Q15 via coordinator: the chicken threshold follows SoloLeveling. Shipped combat.chickenPct default 25 (range 10-45, internal/env/tuning_combat.go); owner's old note said keep 10; data/seeds/heldout.d/chickenprior.json used prior-art 10. If SoloLeveling has no chicken rule, say so and stop: tell the coordinator. Start the worker after barbdual3/potiontier2/mercchurn report.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 SoloLeveling chicken rule read from the prior art itself per class/mode with file and line cited, or stated absent
- [x] #2 chickenPct set as data in the class profile (no class literals in Go), two-build test, value change reported (shipped 25; old owner note 10)
- [x] #3 short scenario or arm-assert proof with a measures line
<!-- AC:END -->
