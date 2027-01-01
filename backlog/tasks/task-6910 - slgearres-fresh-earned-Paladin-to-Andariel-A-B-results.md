---
id: TASK-6910
title: 'slgearres: fresh earned Paladin to Andariel, A/B results (partial)'
status: Done
assignee:
  - live-agent
created_date: '2026-12-07T08:00:00Z'
updated_date: '2026-12-07T08:00:00Z'
labels:
  - bot
  - chore
  - lane-lab
dependencies: []
priority: medium
ordinal: 737000
card: "slgearres"
no_milestone: "owner experiment 2026-12-06"
branch: agent/slgear2
verified: U
partial: true
partial_reason: "seeds 2604 and 2605 relaunched on tip 9a9177103; the table is written for seeds 2600 to 2603"
owns:
  - "docs/probes/slgear-earned-2026-12-07.md"
  - "docs/gear-score-equip.md"
evidence: "runner results of jobs 20261206-225811-3de70b-995d64, 20261206-232950-17ec1-d20169, 20261207-023131-32d555-2d312d, 20261207-023219-32f9d9-20e068, 20261207-042615-81d57-a1b898, 20261207-051716-146c13-76af5b"
result: "obsolete (partial record kept): the SL start table plus gear-score A/B on seeds 2600 to 2603 is written in docs/probes/slgear-earned-2026-12-07.md (EARNED, UNDECIDED, n small); the question it served was decided by the owner order of 2026-12-17 (switch everything to the SoloLeveling setup after the aligned earned kills, docs/decisions.md 2026-12-17 line). Seeds 2604 and 2605 were never added (AC 2 not claimed). Closed by bclean-todo1 2026-12-20."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner asked for the SoloLeveling start table with gear score equip measured against the default, fresh earned Paladin to Andariel. Done when: the table of seeds 2600 to 2605 is complete; this card records seeds 2600 to 2603.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 comparison table of seeds 2600 to 2603 with reasons for non-counting runs
- [x] #2 seeds 2604 and 2605 added when their runs finish (obsolete: obsolete (partial record kept): the SL start table plus gear-score A/B on seeds 2600 to 2603 is written in docs/probes/slgear-earned-2026-12-07.md (EARNED, UNDECIDED, n small); the question it served was decided by the owner ...)
<!-- AC:END -->

remaining: seeds 2604 and 2605 added when their runs finish. (To Do 2026-12-17 by tools/backlog/reap_stale.py: partially merged, no unmerged branch commit for 10 days (limit 3), not in the merge queue; set In Progress when work restarts.)
