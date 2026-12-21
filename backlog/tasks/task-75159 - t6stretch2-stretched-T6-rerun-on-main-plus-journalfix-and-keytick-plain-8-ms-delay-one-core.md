---
id: TASK-75159
title: >-
  t6stretch2: stretched T6 rerun on main plus journalfix and keytick (plain, 8
  ms delay, one core)
status: Done
assignee:
  - live-agent
created_date: '2026-12-19T21:27:00Z'
updated_date: '2026-12-20T00:00:00Z'
labels:
  - docs
  - probe
  - lane-lab
milestone: m-14
dependencies: []
priority: high
ordinal: 69081000
card: "t6stretch2"
branch: agent/t6stretch2
lane: next
verified: live
controls: "1 claim: same-seed runs on main+journalfix+keytick compare identical, label exploratory; 2 event: all 60000 ticks and 4 game boundaries or first divergence; 3 entry: fresh Sorceress Dety, seed 23, no setup writes; 4 gear: none set, autoloot on; 5 seeds: one seed, n=5 runs (A,B plain, C 8 ms delay, D,E one core); 6 code: bot dc130bd8 (throwaway merge of origin/main 3a38993fc, journalfix, keytick), d2d P5 f9178f48; 7 clock: 60000 ticks, nice 19, at most 2 d2d, PAR=2; 8 judge: d2ddet compare without -ignore, exit codes; 9 can fail: yes, four pairs failed; 10 rule: identical to the last record or first divergence reported"
owns:
  - "docs/probes/sr-p5-t6-stretch2.md"
exclusive: []
contracts: []
result: "Closed 2026-12-20 (cleanup TASK-75229): probe done: the record is RED but smaller (wall-polled boundary state, yield refusal hold), both later fixed and re-measured in sr-p5-t6-stretch3.md (GREEN apart from the run-end save race) and stretch5.md; the doc is the deliverable. Original result: RED, smaller: plain twin and one-core run D identical to the run-end race (4 games, 244 checkpoints); delayed run diverges at game boundary (wall-polled state, record 81375) and, filtered, at the wall yield-refusal hold (game 4 tick 16043); pinned run E at a skipped dump quests (game 2 tick 1826). Headless d2d, not verified in the live game."
evidence: "docs/probes/sr-p5-t6-stretch2.md; pair.sh s2 (seed 23, 60000 ticks, autoloot on) on main + journalfix + keytick, d2ddet compare without -ignore; cleanup 2026-12-20: docs/probes/sr-p5-t6-stretch2.md, stretch3.md, stretch5.md; merge b78c3ecc8d (agent/t6stretch2)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Evidence before journalfix (journalsock, failed-state digest) and keytick (step after input) merge; the one-core divergence at game 2 tick 13785 is expected to remain until guardreg. Headless d2d, the lab worker host, nice 19, at most 2 at once.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 five same-seed headless runs, 60000 ticks, autoloot on, seed 23: plain, one with D2DCTL_DELAY_MS=8 (over 10 wall minutes), one pinned to one core, compared with d2ddet compare and no -ignore state, on a bot built from main merged with agent/journalfix and agent/keytick
- [x] #2 verdict identical to the end of all games, or the first divergence with record number, tick and the first differing command with file and line
- [x] #3 the record lists the activities in the runs (areas, deaths, town trips) from the logs
<!-- AC:END -->
