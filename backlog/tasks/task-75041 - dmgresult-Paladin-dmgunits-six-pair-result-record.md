---
id: TASK-75041
title: 'dmgresult: Paladin dmgunits six-pair result record'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T11:46:00Z'
updated_date: '2026-12-18T11:57:00Z'
labels:
  - docs
  - research
  - lane-ops
milestone: m-14
dependencies: []
priority: medium
ordinal: 69010000
card: "dmgresult"
branch: agent/dmgresult
lane: now
verified: live
result: "Closed 2026-12-20 (cleanup TASK-75229): research doc is on main and its numbers come from 12 earned lab runs (zero writes after start); nothing further to check live. Original result: merged, not verified live beyond the lab runs; numbers from lane-lab"
evidence: "12 EARNED lab runs on pin 0ecc4857b, status per run read from the lab run dir DMG/; doc docs/probes/dmgunits-paladin-2026-12-18.md; cleanup 2026-12-20: docs/probes/dmgunits-paladin-2026-12-18.md on main; 12 EARNED lab runs, pin 0ecc4857b (S); merge 623a4ee65b (agent/dmgresult)"
owns:
  - "docs/probes/dmgunits-paladin-2026-12-18.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Record the six Paladin pairs of the dmgunits arms (card TASK-22500, row data/darklaunch/bot.monDmgPct.json) run on 2026-12-18 by lane-lab on pin 0ecc4857b: table, sums, the enable-criterion reading, the open question (3005 dmgfix RED by one life-zero-alive hit on a pin that has the 20 s respawn grace). Doc only; numbers are lane-lab's report (R), the files are in the lab run dir (DMG/...), the table script is in the lab cache.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 doc with six-pair table, sums and criterion reading, numbers tagged R or V
<!-- AC:END -->
