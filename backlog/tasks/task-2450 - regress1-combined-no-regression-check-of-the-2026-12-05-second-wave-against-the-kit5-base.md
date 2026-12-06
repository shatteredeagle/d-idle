---
id: TASK-2450
title: 'regress1: combined no-regression check of the second wave of 2026-12-05'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-05T21:30:00Z'
updated_date: '2026-12-05T21:30:00Z'
labels:
  - bot
  - probe
dependencies: []
priority: high
ordinal: 2450000
card: "regress1"
no_milestone: "owner policy 2026-12-05: ship proven changes ON, then one combined regression check"
branch: agent/regress1
lane: next
verified: U
owns:
  - "docs/probes/regress1-2026-12-05.md"
  - "data/seeds/heldout.d/regress1.json"
evidence: "docs/probes/regress1-2026-12-05.md"
result: "TODO"
controls: "claim, seeds, arms and rule are in data/seeds/heldout.d/regress1.json (registered before any run); see docs/probes/regress1-2026-12-05.md section Controls"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: about thirty lanes merged ON on 2026-12-05 without their own arena run (every lab host refused starts). Done when: one combined check of the notarized base commit 8ca7f71d3 against origin/main shows no class below the base by three kills of twelve, or the lane that caused it is named by bisect.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 seeds registered before any run (data/seeds/heldout.d/regress1.json)
- [ ] #2 Paladin, Sorceress and Necromancer cells at clvl 18 run for the base and the new arm, 12 seeds each, A/A for the Paladin
- [ ] #3 a verdict per class; a regression is bisected to a lane (docs/probes/regress1-2026-12-05.md)
<!-- AC:END -->
