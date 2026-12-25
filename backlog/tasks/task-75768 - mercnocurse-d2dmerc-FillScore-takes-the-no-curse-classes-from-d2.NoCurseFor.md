---
id: TASK-75768
title: 'mercnocurse: d2dmerc FillScore takes the no-curse classes from d2.NoCurseFor'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-24T21:41:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies: []
priority: medium
ordinal: 69370000
card: "mercnocurse"
no_milestone: "follow-up of mercfill"
branch: agent/mercnocurse
lane: next
verify: live
verified: U
result: "merged, not verified live: FillScore reads the no-curse classes from d2.NoCurseFor and returns an error for an unknown class; noCurseScore map deleted; no caller outside d2dmerc"
evidence: "go test -p 1 ./internal/d2dmerc; go vet ./internal/bot ./cmd/d2bot ./internal/leveler"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "inert until mercstatsrc and mercjudge land; no live check"
started: 2026-12-24
owns:
  - "internal/d2dmerc/d2dmerc.go"
  - "internal/d2dmerc/d2dmerc_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Live check: inert until mercstatsrc and mercjudge land; no live check (live check)
<!-- AC:END -->
