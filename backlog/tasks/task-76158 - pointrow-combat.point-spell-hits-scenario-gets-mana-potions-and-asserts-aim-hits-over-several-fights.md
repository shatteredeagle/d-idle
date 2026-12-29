---
id: TASK-76158
title: 'pointrow: combat.point-spell-hits scenario gets mana potions and asserts aim hits over several fights'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-29T17:56:00Z'
labels:
  - bot
  - probe
  - lane-hero
dependencies: []
priority: medium
ordinal: 69515000
card: "pointrow"
serves: "evidence"
no_milestone: "scenario data fix from TASK-74865, lab runs it later"
branch: agent/pointrow
lane: next
verified: U
controls: TODO
owns:
  - "tools/provingground/scenarios/combatdrills.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TASK-74865. Fix owner is the scenario, not hero code (aim code pinned by TestPointSpellRowAimsOnlyWithMana). Done when the row can no longer be green or red on the opening-spell mana coin.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 combat.point-spell-hits has mana potions in pre.belt or pre.pack and asserts aim hits over several fights
- [ ] #2 combat.traps-stand checked on current main (fb86e1e851 in tree); result says what the row needs, no change unless it is red offline
<!-- AC:END -->
