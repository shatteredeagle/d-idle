---
id: TASK-76158
title: 'pointrow: combat.point-spell-hits scenario gets mana potions and asserts aim hits over several fights'
status: Done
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
controls: "scenario data only, no run yet; CHEATED setup (level, spawn, skill point, mp2 kit), mechanics not balance; seed 11 one cell; assert not yet seen RED, lab runs later"
owns:
  - "tools/provingground/scenarios/combatdrills.json"
  - "tools/provingground/golden/setup-played.tsv"
exclusive: []
contracts: []
result: "Scenario data only, not verified live (lab runs the rows later). (1) combat.point-spell-hits now has 12 mp2 in pre.items and 4 in pre.belt (SETUP) and asserts the aim summary line (hits>=1) in at least 2 fights (min 2), no longer a one-cast mana coin. (2) combat.traps-stand: checked offline on main with fb86e1e851 in tree; the row is coherent (marker 'combat trap skill=' still logged, setup points via skills), unchanged; needs a lab re-run on current main."
evidence: "python3 json load of combatdrills.json; tools/preflight-local.sh; pin test TestPointSpellRowAimsOnlyWithMana (existing)"
updated_date: '2026-12-29 18:13'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TASK-74865. Fix owner is the scenario, not hero code (aim code pinned by TestPointSpellRowAimsOnlyWithMana). Done when the row can no longer be green or red on the opening-spell mana coin.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 combat.point-spell-hits has mana potions in pre.belt or pre.pack and asserts aim hits over several fights
- [x] #2 combat.traps-stand checked on current main (fb86e1e851 in tree); result says what the row needs, no change unless it is red offline
<!-- AC:END -->
