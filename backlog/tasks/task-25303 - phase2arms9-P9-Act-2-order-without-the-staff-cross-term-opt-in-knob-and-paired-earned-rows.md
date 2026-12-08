---
id: TASK-25303
title: >-
  phase2arms9: P9 Act 2 order without the staff cross term, opt-in knob and
  paired earned rows
status: Done
assignee:
  - live-agent
created_date: '2026-12-08T22:06:00Z'
updated_date: '2026-12-08T23:14:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: medium
ordinal: 18213000
card: "phase2arms9"
no_milestone: "phase 2 of the progression-gate review"
branch: agent/phase2arms9
lane: next
ship: on
evidence: scenario level.fresh-act2-nostaffx; default off, no canary effect
verified: U
owns:
  - "internal/env/tuning_quests.go"
  - "internal/env/staffx_test.go"
  - "internal/questboard/state.go"
  - "internal/questboard/exec.go"
  - "internal/questboard/dropreq_test.go"
  - "internal/bot/questauto.go"
  - "internal/bot/questboard.go"
  - "internal/bot/questdrop_test.go"
  - "tools/provingground/scenarios/levelfresh.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-banked.tsv"
  - "data/seeds/heldout.d/act2arm9.json"
result: "Opt-in knob quests.staffNeedsRadament (default 1 = shipped order, zero-diff: nil Options.DropRequires, all shipped rows and data unchanged) drops the one cross term requires:radament of horadric_staff in data/questboard/act2.json. Rows level.fresh-act2-nostaffx (Paladin, seeds 3800-3803, control level.fresh-act2 seed 2800), level.fresh-act2-sorc (control, 3804-3807) and level.fresh-act2-sorc-nostaffx (3808-3811), expect_label Earned, seeds in data/seeds/heldout.d/act2arm9.json. The control never taps the staff chain, so treatment rows also tap tainted_sun and horadric_staff (confound named in the row notes). Not run: no lab run, nothing verified live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 knob quests.staffNeedsRadament (default 1) drops the horadric_staff requires radament; zero-diff at default
- [x] #2 paired Act 2 rows with registered seeds, tiers and golden, two classes
<!-- AC:END -->
