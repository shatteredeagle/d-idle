---
id: TASK-75147
title: 'pgclass: which Proving Ground scenarios can run on the ScenarioRunner (classify, gap list, pilot)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-19T18:52:00Z'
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
verified: U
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
- [ ] #1 every Proving Ground scenario classified A (scriptable with no bot decision, can move now), B (needs the bot, waits for the bot seam) or C (needs the real game), with the rule used and counts
- [ ] #2 a gap list: what the runner's scenario file lacks compared with internal/scenario (setup verbs, assertions, goals)
- [ ] #3 a pilot of three to five group-A scenarios chosen, each run on both paths with the result compared, or the reason it could not be run
<!-- AC:END -->
