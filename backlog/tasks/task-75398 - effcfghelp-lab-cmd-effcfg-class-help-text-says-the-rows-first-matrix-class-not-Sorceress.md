---
id: TASK-75398
title: 'effcfghelp-lab: cmd/effcfg --class help text says the row''s first matrix class, not Sorceress'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-22T17:49:00Z'
labels:
  - bot
  - chore
  - lane-lab
dependencies: []
priority: low
ordinal: 69232000
card: "effcfghelp"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/labpatches
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "go run ./cmd/effcfg --help shows the new text"
owns:
  - "cmd/effcfg/main.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 help text at cmd/effcfg/main.go:37 matches the TASK-75358 behaviour (agent/silentsorc-lab, merge first)
- [ ] #2 Live check: go run ./cmd/effcfg --help shows the new text (live check)
<!-- AC:END -->
