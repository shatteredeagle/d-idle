---
id: TASK-1599
title: 'dark-bot.savePointInPlace: dark-launch knob bot.savePointInPlace (ledger mirror)'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-04T02:35:13Z'
labels:
  - bot
  - feature
  - lane-ops
  - dark
  - by-design
milestone: m-13
dependencies: []
priority: medium
card: "dark-bot.savePointInPlace"
mirror: darklaunch
knob:
  - "bot.savePointInPlace"
owns:
  - "data/darklaunch/bot.savePointInPlace.json"
exclusive: []
contracts: []
lane: waiting-owner
lane_note: "backlog cleanup 2026-12-20: ledger row bot.savePointInPlace is by_design (owner-gated) and the mirror is now Deferred. Owner question (open since 2026-12-05, ledger note 'owner decision pending'): turn on the adaptive save point (bot.savePointCapMin and bot.savePointRiskPct, arm B of docs/adaptive-save.md) and the in-place d2d save verb (bot.savePointInPlace) after a measured arm, or keep today's fixed save interval with all three at 0? Code card TASK-1597 (adaptsave) is in Verify."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Mirror of data/darklaunch/bot.savePointInPlace.json, kept by tools/backlog/darkcards.py sync: edit the ledger, not this card. Built by: adaptsave (branch agent/adaptsave). Why off: The save point as a Save and Exit plus re-entry costs the video feed and per-game state; the d2d save verb writes the same file in place. Built and tested offline with a fake saver only; the verb has not been run for save points on the lab (U). Enable criteria: Lab soak on a d2d run started without --no-save (docs/adaptive-save.md): restarts per game hour down against the control arm, no lost progress after a scripted kill -9 (xp after relaunch within one save point of the last 'save point: saved in place' line), and 'writes after start: 0'; no hard breach. Review by: 2026-12-06.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 the ledger row graduates (default-on, knob deleted) or retires
<!-- AC:END -->
