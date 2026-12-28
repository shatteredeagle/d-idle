---
id: TASK-76058
title: 'barbsafety: why the Barbarian''s Andariel runs are cancelled by the safety town-portal (G1 fail) and one proposed change'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-28T05:24:00Z'
labels:
  - bot
  - research
  - lane-bot
milestone: m-22
dependencies: []
priority: medium
ordinal: 69467000
card: "barbsafety"
serves: "bot-pilot"
branch: agent/barbsafety
lane: next
verified: U
result: "Research note docs/research/barb-andariel-safety-portal-2026-12-28.md from the four arm logs (V counts, J cause): the safety town-portal at 66 to 73 percent life is only a quarter to a third of the Andariel cancels (12/30, 24/99, 2/7, 1/5); the larger fact is poverty (median gold 35 to 61 at about 500 town trips per arm, 60 to 70 percent of trips with 0 healing potions) and the guard potion-burst rule (5 drinks in 20 s with hostiles near becomes a town portal; 162 to 282 per arm). ONE proposed test, no play code changed: arm knob bot.potionBurstN=7 on row level.fresh-andariel-bar-b (same seeds, Earned, stop-loss), moving into the Barbarian profile data only if it wins. Not verified live; cause is J."
evidence: "zstd -dc of the four *.bot.log.zst, counts of safety decision, boss run cancelled from outside, town trip and guard: potion burst lines; python scripts not committed"
owns:
  - "docs/research/barb-andariel-safety-portal-2026-12-28.md"
exclusive: []
contracts: []
updated_date: '2026-12-28 05:30'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator 2026-12-28: G1 Barbarian FAIL at pin d07a200e9c (1 GREEN, 3 RED at the 4000 vmin cap), competence floor, KEEP READY. Same line as boss.retreat and retreatPct (one change per night).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 evidence from the arm logs under ~/.cache/andyrecert/exp-g1-bar-*: boss runs, cancels by the safety town-portal with life at cancel, deaths, potions at the gate, per arm (129359 to 129362)
- [x] #2 ONE proposed change as a Barbarian build or profile value in data (not a Go literal) with the answer to: is the threshold class-specific, is potion supply short at the gate, does the arm lose more by cancelling than by fighting; handed to lane-lab as an earned arm test; no play code changed without the lab verdict
<!-- AC:END -->
