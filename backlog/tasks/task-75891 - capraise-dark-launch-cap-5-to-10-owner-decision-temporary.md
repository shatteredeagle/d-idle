---
id: TASK-75891
title: 'capraise: dark-launch cap 5 to 10 (owner decision, temporary)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-26T13:31:00Z'
updated_date: '2026-12-26T14:55:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: high
ordinal: 69406000
card: "capraise"
no_milestone: "dark launch"
branch: agent/capraise
lane: next
ship: on
evidence: darklaunch check ok
verified: U
result: "merged, not verified live: dark-launch cap raised 5 to 10 (owner decision 2026-12-26, temporary); ratchet_by 2027-01-02; no knob row touched"
controls: "free: config number and doc line only"
owns:
  - "data/darklaunch-cap.json"
  - "docs/process/dark-launch.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The four ready dark knobs (bot.portalNoWait, town.beltStripClick, items.oneHand2h, combat.runsByAI) fail the cap check at 5. The owner raised the cap to 10 temporarily on 2026-12-26; the coordinator ratchets it down weekly.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 data/darklaunch-cap.json cap is 10 with the owner decision recorded and ratchet_by moved; docs/process/dark-launch.md Cap section names the decision
- [x] #2 python3 -I tools/darklaunch/check.py and test_check.py pass
<!-- AC:END -->
