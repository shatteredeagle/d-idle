---
id: TASK-69107
title: 'darkext: extend review-by of loot.rulesEngineLate and respec.planSwitch to 2026-12-18'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-12T00:13:00Z'
labels:
  - ops
  - chore
  - lane-lab
milestone: m-13
dependencies: []
priority: medium
ordinal: 68703000
card: "darkext"
branch: agent/darkext
lane: next
verified: U
result: "Extended review_by of loot.rulesEngineLate and respec.planSwitch to 2026-12-18; check.py accepts reviewed_on (7 days, owner popup 2026-12-11). Not verified live (data only)."
evidence: "merged to main, merge commit f9b841028 (board-close sweep 2026-12-17: status from the card and git, no new run)"
owns:
  - "tools/darklaunch/check.py"
  - "tools/darklaunch/test_check.py"
  - "docs/process/dark-launch.md"
  - "data/darklaunch/loot.rulesEngineLate.json"
  - "data/darklaunch/respec.planSwitch.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Both rows review_by 2026-12-18 with a true reason; hygiene clean; no code change
<!-- AC:END -->
