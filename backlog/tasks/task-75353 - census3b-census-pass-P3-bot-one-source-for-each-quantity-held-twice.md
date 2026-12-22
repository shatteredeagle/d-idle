---
id: TASK-75353
title: 'census3b: census pass P3 bot: one source for each quantity held twice'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-22T13:56:00Z'
labels:
  - bot
  - chore
  - lane-bot
dependencies:
  - TASK-75352
priority: medium
ordinal: 69212000
card: "census3b"
no_milestone: "Fable gap closure 2026-12-22 (owner order: every review recommendation implemented); tracker TASK-75278"
branch: agent/census3b
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "commands-only pair identical before and after on the same seed"
owns:
  - "internal/env/tuning.go"
  - "internal/env/tuning_bot.go"
  - "internal/env/tuning_route.go"
  - "internal/env/tuning_nav.go"
  - "docs/knobs.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
R3 4.1 item 8 pass P3, bot half, after the hero half (ADR 0045 seam rule: hero first). Same A1 limit as census3h.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 List every bot-lane quantity held by two knobs or constants with file and line in the card result
- [ ] #2 Each duplicate is reduced to one source and the other knob deleted in the same card; the knob count printed on the card falls
- [ ] #3 go test of the touched packages passes; test on two builds reads the surviving source
- [ ] #4 Live check: commands-only pair identical before and after on the same seed (live check)
<!-- AC:END -->
