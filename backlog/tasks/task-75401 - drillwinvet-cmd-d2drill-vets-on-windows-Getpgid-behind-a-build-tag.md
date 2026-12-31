---
id: TASK-75401
title: 'drillwinvet: cmd/d2drill vets on windows (Getpgid behind a build tag)'
status: Done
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
verified: offline
result: 'cmd/d2drill vets on windows; pgidOf and kill moved behind build tags (Unix unchanged); not a play change'
live_check: "GOOS=windows go vet ./cmd/d2drill is clean"
owns:
  - "cmd/d2drill/"
exclusive: []
contracts: []
evidence: "GOOS=windows go vet ./cmd/d2drill clean on origin/main tip 2026-12-29 (board-drift); Merge agent/drillwinvet changed cmd/d2drill/d10_pgid_unix.go"
board_note: "closed by board-drift 2026-12-29: merged on origin/main, all boxes ticked; stale partial lines dropped"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 GOOS=windows go vet ./cmd/d2drill clean
- [x] #2 native vet and tests of cmd/d2drill pass, no Unix behaviour change
- [x] #3 Live check: GOOS=windows go vet ./cmd/d2drill is clean (live check)
<!-- AC:END -->
