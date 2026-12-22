---
id: TASK-75450
title: 'econstall: unattended death-rate pause must not freeze a broke hero (enable bot.deathPauseResumeMin default; CFG)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-22T21:37:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 69245000
card: "econstall"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/economystall
lane: next
verify: live
verified: U
result: "diagnosed only, not verified live; fix not implemented (CFG, owner picks the value)"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "a Sorceress broke-in-town arm leaves town and farms gold within N minutes, no economy-stall line spam"
owns:
  - "internal/env/tuning_bot.go"
  - "data/darklaunch/bot.deathPauseResumeMin.json"
  - "docs/knobs.md"
  - "docs/probes/economystall-2026-12-22.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Diagnosis page docs/probes/economystall-2026-12-22.md exists and is true
- [ ] #2 bot.deathPauseResumeMin default set (owner/coordinator picks the value; arms.txt used 30) with the dark-launch row retired, test on Sorceress and Paladin that a death-rate pause ends by itself
- [ ] #3 Earned arm SXB6115 re-run shows 'self pause ended by timeout' and no frozen Paused state
- [ ] #4 Live check: a Sorceress broke-in-town arm leaves town and farms gold within N minutes, no economy-stall line spam (live check)
<!-- AC:END -->
