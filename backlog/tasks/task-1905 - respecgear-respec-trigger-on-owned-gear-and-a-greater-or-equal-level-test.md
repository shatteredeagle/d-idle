---
id: TASK-1905
title: 'respecgear: respec trigger on owned gear and a greater-or-equal level test (SoloLeveling idea)'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-05T20:00:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: medium
ordinal: 764000
card: "respecgear"
no_milestone: "follows sololeveling research"
branch: agent/respecgear
lane: later
verified: U
result: ""
owns:
  - "internal/leveler/respecwhen.go"
  - "internal/leveler/respecwhen_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: SoloLeveling fires its second respec the moment the final gear exists (Globals.js lines 58-101) and a forced town trip at the respec level (MiscOverrides.js line 309), but tests clvl equality (Quest.js line 384), which can miss. Our respec design is level only (docs/design/respec-2026-11-30.md). Done when: a pure `RespecDue` takes at_clvl, an optional required item, token state and town state, uses greater-or-equal, and ships dark behind the existing respec knob. Does not change the design doc (not owned).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 RespecDue is pure and table driven; no class literal
- [ ] #2 hero past at_clvl still gets the respec; hero without the required item does not
- [ ] #3 two builds in tests
<!-- AC:END -->
