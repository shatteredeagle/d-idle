---
id: TASK-75944
title: 'doorkill: runner verdict and boss_killed record disagree (seed 7503: GREEN in run A, RED in run B with the boss killed)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-27T00:52:00Z'
labels:
  - bot
  - bug
  - lane-lab
dependencies: []
priority: high
ordinal: 69426000
card: "doorkill"
no_milestone: "lab trust"
branch: agent/lab-cards-2026-12-26i
lane: next
verified: U
partial: true
partial_reason: "investigation only; verdict policy open"
result: "investigation only, no code change: (a) GREEN comes from the combat kill path=board line, the boss run line is absent when the hero dies before the boss script returns; (b) VOID is the designed leveler-kill class (official.go ClassifyMeasured), boss_killed assert ignores path (logline.go logPattern); (c) not reproducible, no stored RED has an Andariel kill line and REPEAT-A/B are not on disk. Policy choices reported to the lead; not verified live"
owns:
  - "internal/scenario/official.go"
  - "internal/scenario/doorbench.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Found 2026-12-26 by lane-lab: repeat probe sxo3010 pk4 seeds 7500-7504 run twice: seed 7503 GREEN (4.95 min) in one run and RED (9.32 min) in the other although results.tsv says killed=1 for both. Fable review: 18 stored runs disagree (10 GREEN without a killed=true line, 8 VOID killed by the leveler). Owner unclear: internal/scenario judge vs bot log; owns path is a placeholder, coordinator settles.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 one kill definition across runner status, boss_killed assert and bot log line for the 18 stored runs; same-second boss+hero death has a stated verdict
<!-- AC:END -->
