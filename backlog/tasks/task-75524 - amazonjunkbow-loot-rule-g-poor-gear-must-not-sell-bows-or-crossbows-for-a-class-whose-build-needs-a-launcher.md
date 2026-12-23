---
id: TASK-75524
title: 'amazonjunkbow: loot rule g-poor-gear must not sell bows or crossbows for a class whose build needs a launcher'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T07:42:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies: []
priority: medium
ordinal: 69287000
card: "amazonjunkbow"
no_milestone: "hero fix 3"
branch: agent/amazonherocards
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "an earned Amazon rerun: no Short Bow sold as junk, a bow equipped"
started: 2026-12-23
owns:
  - "data/loot/rules.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
from docs/probes/amazoncast-cause-2026-12-23.md (agent/amazoncastbug 80cecfcdb0; cause V: the Amazon never wielded a bow, so every bow skill was dropped by gearFilter and she cast plain Attack: 155400 hits in run R). Coordinator order 2026-12-23: bot lead cuts the hero-lane cards, the coordinator briefs hero workers. The bot half is TASK-75521 amazonlauncher (leveler slotsFor + main_attack rows). Owns is a guess (data/loot/rules.json): the worker greps g-poor-gear for the real file and widens owns inside the hero lane.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 the loot data row (rule g-poor-gear) keeps launchers for a class whose build asks for one; find the real rule file (grep g-poor-gear) and add it to owns; test on two classes
- [ ] #2 effcfg --app --check reported
- [ ] #3 Live check: an earned Amazon rerun: no Short Bow sold as junk, a bow equipped (live check)
<!-- AC:END -->
