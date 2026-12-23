---
id: TASK-75549
title: 'bossrunrecord: per-run weapon, life, potions and boss hp at each decision'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T13:01:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: medium
ordinal: 69302000
card: "bossrunrecord"
no_milestone: "follow-up cards of the amazonboss2 study (TASK-75542)"
branch: agent/amazoncards
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "n/a: tooling spec"
started: 2026-12-23
owns:
  - "docs/probes/bossrunrecord-spec-2026-12-23.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: docs/probes/amazonboss2-cause-2026-12-23.md section 6 item 7 (the per-run table had to be rebuilt from a 1.2 million line log). Lab lane tooling card: spec first (fields: weapon, our life, potions, boss hp percent, retreat reason at each decision). Owns is the spec doc; code owns are added when the lab lane takes it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 spec doc lists the fields and where the run record writes them
- [ ] #2 Live check: n/a: tooling spec (live check)
<!-- AC:END -->
