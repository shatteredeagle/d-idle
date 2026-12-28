---
id: TASK-76067
title: 'amastall: Amazon stall exit, design options costed and an A/B spec'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-28T14:26:00Z'
labels:
  - bot
  - research
  - lane-bot
milestone: m-22
dependencies: []
priority: medium
ordinal: 69474000
card: "amastall"
serves: "bot-pilot"
branch: agent/amastall
lane: next
verified: U
result: "Design note: option 3 (javelin Jab fallback, play code, hero lane) removes the stall state, option 1 (gold hold for two arrow buys, mostly data) prevents it, option 2 (sell more) is a supplement; A/B spec for two nights. No play code changed. Not verified live."
evidence: "source reads of ammo.go, ammofirst.go, poverty.go, gear_test.go (Jab accepts javelin), docs/earlygame.md start kit; tools/preflight-local.sh"
owns:
  - "docs/research/amazon-stall-exit-design-2026-12-28.md"
exclusive: []
contracts: []
updated_date: '2026-12-28 14:26'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator request after the ammoFirst arms (1 of 4 recovered, ammoFirstQty 140 failed on 129429). Design only; implementation cards follow the lab verdict.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Three exit options costed against the code, with data vs play-code split and risks
- [x] #2 A/B spec for lane-lab; no play code changed before the verdict
<!-- AC:END -->
