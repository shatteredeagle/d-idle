---
id: TASK-75169
title: >-
  t6stretch3: stretched T6 on the combined tree (all bot fixes), plain vs
  delayed vs one-core
status: Done
assignee:
  - live-agent
created_date: '2026-12-19T23:28:00Z'
updated_date: '2026-12-20T00:35:00Z'
labels:
  - docs
  - probe
  - lane-lab
milestone: m-14
dependencies: []
priority: high
ordinal: 69089000
card: "t6stretch3"
branch: agent/t6stretch3
lane: next
verified: U
result: 'GREEN apart from the known 3-tick run-end save race: six same-seed headless runs (plain, twin, 8 ms delayed 15 min, one-core alone, one-core pair) identical for 382k records and 243 to 244 checkpoints through all five games; game 2 tick 1826 and tick 5455 guard fire both gone. Headless d2d, not the live game. docs/probes/sr-p5-t6-stretch3.md'
evidence: 'det-st3 pair.sh s3 d2bot.s3 23 60000 40m 6 (PAR=1 AUTOLOOT=on DELAY_RUN=C DELAY_MS=8 PIN_RUN=D,E,F), d2ddet compare no filter, scratch tree origin/main + 6 branches'
controls: "1 claim: same-seed determinism of the bot plus d2d on one build, one seed; 2 measured event: all six runs end exit 0 with the journal compared; 3 fresh Sorceress Dety, no setup writes; 4 free: no gear gate; 5 seed 23 only, n=1 per arm; 6 bot sha e74dd7299b572c67, P5 d2d f9178f4806ec; 7 virtual 60000 ticks, 40m wall cap, PAR=1, load under 8; 8 d2ddet compare, no filter; 9 free: the comparer is known to go red (stretch 2); 10 free: probe, a red pair gets a card text in the doc"
owns:
  - "docs/probes/sr-p5-t6-stretch3.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Evidence before the code batch merges: featsread worker saw the one-core pair still diverge at tick 5455 (guard fire missing in one run) on a tree WITHOUT guardreg (bc715908b); this run adds it. Headless d2d, lab worker host, nice 19, at most 1 d2d at a time, load under 8.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 five same-seed headless runs (seed 23, 60000 ticks, autoloot on): plain A, plain twin, delayed (D2DCTL_DELAY_MS=8, over 10 wall minutes), one-core alone, one-core pair, on a bot built from main merged with agent/journalfix, keytick, guardreg, yieldclock, featsread and waitpoll; d2ddet compare with no filter and no -ignore
- [x] #2 verdict identical to the end of all games for every pair, or the first divergence per pair with record, game, tick and the first differing command with file and line
- [x] #3 the pinned divergences seen before (game 2 tick 1826 dump quests; tick 5455 missing guard fire) are named as gone or still present
<!-- AC:END -->
