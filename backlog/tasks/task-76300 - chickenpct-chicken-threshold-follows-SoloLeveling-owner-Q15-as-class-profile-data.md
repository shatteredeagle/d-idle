---
id: TASK-76300
title: 'chickenpct: chicken threshold follows SoloLeveling (owner Q15), as class-profile data'
status: Proposed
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
  - "data/modevars"
  - "internal/env/tuning_combat.go"
  - "internal/combat/classdata/profiles.json"
  - "internal/combat/chickenpct_test.go"
  - "docs/chickenpct.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner 2027-01-02 Q15 via coordinator: the chicken threshold follows SoloLeveling. Shipped combat.chickenPct default 25 (range 10-45, internal/env/tuning_combat.go); owner's old note said keep 10; data/seeds/heldout.d/chickenprior.json used prior-art 10. If SoloLeveling has no chicken rule, say so and stop: tell the coordinator. Start the worker after barbdual3/potiontier2/mercchurn report.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 SoloLeveling chicken rule read from the prior art itself per class/mode with file and line cited, or stated absent
- [ ] #2 chickenPct set as data in the class profile (no class literals in Go), two-build test, value change reported (shipped 25; old owner note 10)
- [ ] #3 short scenario or arm-assert proof with a measures line
<!-- AC:END -->
