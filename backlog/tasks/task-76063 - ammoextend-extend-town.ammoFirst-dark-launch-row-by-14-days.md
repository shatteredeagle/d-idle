---
id: TASK-76063
title: 'ammoextend: extend town.ammoFirst dark-launch row by 14 days'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-28T10:55:00Z'
labels:
  - bot
  - chore
  - lane-bot
milestone: m-22
dependencies: []
priority: medium
ordinal: 69471000
card: "ammoextend"
serves: "bot-pilot"
branch: agent/ammoextend
lane: next
verified: U
result: "Five dark-launch rows (town.ammoFirst, town.classSupply, combat.darkMarks, combat.noPotionHomePct, combat.buffByLevel): review_by replaced by review_after 2027-01-11 (documented earned-run rule; the 3-day review_by cap forbids a 14-day extension), note says earned arm pending, owner decision at the weekly dark-cap ratchet. Knobs stay default 0, no behaviour change. check.py: no FAIL. Data only, not verified live."
evidence: "python3 -I tools/darklaunch/check.py; tools/preflight-local.sh"
owns:
  - "data/darklaunch/town.ammoFirst.json"
  - "data/darklaunch/town.classSupply.json"
  - "data/darklaunch/combat.darkMarks.json"
  - "data/darklaunch/combat.noPotionHomePct.json"
  - "data/darklaunch/combat.buffByLevel.json"
exclusive: []
contracts: []
updated_date: '2026-12-28 11:04'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Amazon arm test pending (amasupply 76062). Data only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 review_after 2027-01-11 replaces review_by with the reason, check.py ok
<!-- AC:END -->
