---
id: TASK-75046
title: 'dlext: extend the review_by of five dark-launch rows by one week'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-18T14:20:00Z'
labels:
  - bot
  - chore
  - lane-ops
milestone: m-13
dependencies: []
priority: high
ordinal: 69011000
card: "dlext"
branch: agent/dlext
lane: now
verified: U
result: "blocked: four rows edited (combat.standOK, town.plan, boss.andarielGateFromPlan, town.tripMaxPerHour); loot.rulesEngineLate 2026-12-30 fails tools/darklaunch check (coordinator row, reviewed_on 2026-12-16 + 7 = 12-23 max); hygiene not green"
evidence: "python3 -m json.tool on all five files ok; tools/ci/check.sh --hygiene-only FAIL darklaunch: loot.rulesEngineLate review_by more than 7 days after reviewed_on; tools/darklaunch/test_check.py 1 of 45 failed (same row)"
owns:
  - "data/darklaunch/combat.standOK.json"
  - "data/darklaunch/town.plan.json"
  - "data/darklaunch/boss.andarielGateFromPlan.json"
  - "data/darklaunch/loot.rulesEngineLate.json"
  - "data/darklaunch/town.tripMaxPerHour.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision 2026-12-18 (popup answer 'Extend'): extend review_by by 7 days for the five rows that come due before the hygiene gate fails every branch on 2026-12-24: combat.standOK (12-19 to 12-26), town.plan (12-22 to 12-29), boss.andarielGateFromPlan, loot.rulesEngineLate, town.tripMaxPerHour (12-23 to 12-30). In each file add to the note 'extended 2026-12-18 (owner): <reason>' with the one-line reason already in the row (still dark, waits for the earned runs); change nothing else. Check data/darklaunch and tools/ci/check.sh --hygiene-only stay green.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 five review_by dates moved by 7 days with a note, hygiene green
<!-- AC:END -->
