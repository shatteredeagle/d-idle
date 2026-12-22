---
id: TASK-75401
title: 'drillwinvet: cmd/d2drill vets on windows (Getpgid behind a build tag)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-22T18:10:00Z'
labels:
  - bot
  - bug
  - lane-lab
dependencies: []
priority: medium
ordinal: 69232000
card: "drillwinvet"
no_milestone: "small vet fix"
branch: agent/drillwinvet
lane: next
verify: live
verified: U
result: 'cmd/d2drill vets on windows; pgidOf and kill moved behind build tags (Unix unchanged); not a play change'
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "GOOS=windows go vet ./cmd/d2drill is clean"
owns:
  - "cmd/d2drill/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 GOOS=windows go vet ./cmd/d2drill clean
- [ ] #2 native vet and tests of cmd/d2drill pass, no Unix behaviour change
- [x] #3 Live check: GOOS=windows go vet ./cmd/d2drill is clean (live check)
<!-- AC:END -->
