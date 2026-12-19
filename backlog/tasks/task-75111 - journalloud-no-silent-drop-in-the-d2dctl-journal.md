---
id: TASK-75111
title: 'journalloud: no silent drop in the d2dctl journal'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-19T16:34:00Z'
updated_date: '2026-12-19T17:20:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-14
dependencies: []
priority: high
ordinal: 69040000
card: "journalloud"
branch: agent/scjournal
lane: next
verified: U
result: "done: hash absent, skipped checkpoint, unparsed tick and journal write failure each log loudly and leave a record; headless unit tests, not verified live (skipped path by code read only)"
evidence: "go test -p 1 ./internal/d2dctl; GOOS=windows go vet ./internal/d2dctl; commit 460937a28"
owns:
  - "internal/d2dctl/journal.go"
  - "internal/d2dctl/journal_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Fable review F6: silent paths at journal.go:81, :258, :248 and unchecked write errors.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 a missing hash reply, a skipped checkpoint and a failed journal write each log a loud line and write a marker record; tests
- [x] #2 no change to env.go (the close log line goes in journal.go)
<!-- AC:END -->
