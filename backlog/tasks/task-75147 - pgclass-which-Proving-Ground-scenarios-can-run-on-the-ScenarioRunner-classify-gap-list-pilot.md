---
id: TASK-75147
title: >-
  pgclass: which Proving Ground scenarios can run on the ScenarioRunner
  (classify, gap list, pilot)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-19T18:52:00Z'
updated_date: '2026-12-20T00:18:00Z'
labels:
  - docs
  - research
  - lane-lab
milestone: m-14
dependencies: []
priority: medium
ordinal: 69074000
card: "pgclass"
branch: agent/pgclass
lane: next
verified: offline
result: "Closed 2026-12-20 (cleanup TASK-75229): classification doc and pilot (6 cain rows GREEN on path 1) are the deliverable; lab evidence, not earned, as the result already says. Original result: A 3, B 398, C 16 of 417 rows (rule and table in docs/research/pg-runner-classification-2026-12-19.md). Pilot: path 1 (PG) GREEN for 6 cain rows; path 2 (runner session tier, no bot) reproduces cain.report, not cain.read (cause U). Lab evidence, not earned; merged, not verified live."
evidence: "tools/provingground/run.sh -id <row> -class Sorceress -seed 11 on the lab d2d line build; d2d --scenario with devctl on the sessiontick fork build 63100bb9e; classification script over tools/provingground/scenarios/*.json; cleanup 2026-12-20: docs/research/pg-runner-classification-2026-12-19.md present on origin/main (checked 2026-12-20); merge e67dadb8cd (agent/pgclass)"
owns:
  - "docs/research/pg-runner-classification-2026-12-19.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner 2026-12-19. Bot first, project second. Runner results count as lab evidence, not earned game runs. Read-only on the Proving Ground; docs only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 every Proving Ground scenario classified A (scriptable with no bot decision, can move now), B (needs the bot, waits for the bot seam) or C (needs the real game), with the rule used and counts
- [x] #2 a gap list: what the runner's scenario file lacks compared with internal/scenario (setup verbs, assertions, goals)
- [x] #3 a pilot of three to five group-A scenarios chosen, each run on both paths with the result compared, or the reason it could not be run
<!-- AC:END -->
