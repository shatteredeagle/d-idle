---
id: TASK-75178
title: 'wallcomments: comments still say wall time where the read is on the env clock'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-20T16:29:00Z'
updated_date: '2026-12-20T17:08:00Z'
labels:
  - bot
  - chore
  - lane-bot
milestone: m-14
dependencies: []
priority: low
ordinal: 69096000
card: "wallcomments"
branch: agent/wallcomments
lane: later
verified: offline
partial: false
result: "Closed 2026-12-20 (cleanup TASK-75229): comment-only change (wall-time wording in linkguard.go); the result already says a live check is N/A. Original result: comment-only: linkguard.go wall-time comments now say env-clock (3 lines); env.go needed no change; tooltips.go not edited (no wall wording on tipMaxAge). Offline, no behaviour change; merged, not verified live is N/A."
evidence: "go vet ./internal/d2denv and go test -p 1 -short -count=1 ./internal/d2denv pass; diff is comments only (git diff of linkguard.go).; cleanup 2026-12-20: git diff is comments only; merge 9db97bb7c2 (agent/wallcomments)"
owns:
  - "internal/d2denv/env.go"
  - "internal/d2denv/linkguard.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Review F5: tipMaxAge, LinkWait/LinkIdle and the link-guard reads are on the env clock on main, only comments say wall time. Comment-only change, no behaviour. (tooltips.go is core: put its comment fix in the report as a patch.)
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Comments match the code; go vet and the package tests pass
<!-- AC:END -->
