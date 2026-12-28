---
id: TASK-76063
title: 'ammoextend: extend town.ammoFirst dark-launch row by 14 days'
status: Proposed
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
result: "town.ammoFirst row: review_by replaced by review_after 2027-01-11 (the 3-day review_by cap after dark_since forbids a 14-day extension; docs/process/dark-launch.md review_after rule), note names amasupply 76062. check.py: row waiting, no FAIL for it. Data only, not verified live."
evidence: "python3 -I tools/darklaunch/check.py; tools/preflight-local.sh"
owns:
  - "data/darklaunch/town.ammoFirst.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Amazon arm test pending (amasupply 76062). Data only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 review_after 2027-01-11 replaces review_by with the reason, check.py ok
<!-- AC:END -->
