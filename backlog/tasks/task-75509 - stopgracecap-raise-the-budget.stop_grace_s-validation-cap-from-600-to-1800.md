---
id: TASK-75509
title: 'stopgracecap: raise the budget.stop_grace_s validation cap from 600 to 1800'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-23T06:24:00Z'
updated_date: '2026-12-23T12:03:00Z'
labels:
  - bot
  - feature
  - lane-lab
dependencies: []
priority: medium
ordinal: 69283000
card: "stopgracecap"
no_milestone: "unblocks act2bwindow 75506"
branch: agent/hygfix-1223
lane: next
verified: offline
result: 'merged, not verified live: budget.stop_grace_s cap 600 -> 1800 (MaxStopGraceS), error text 0 to 1800, TestStopGraceCap (1800 ok, 1801 and -1 rejected); no data row changed (act2bwindow 75506 does that); setup hashes unaffected'
evidence: 'go test -p 1 ./internal/scenario/ ./cmd/d2scenario/ ok; go run ./cmd/d2scenario validate: ok 436 scenarios; tools/preflight-local.sh'
owns:
  - "internal/scenario/official.go"
  - "internal/scenario/official_test.go"
  - "docs/official-rows.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: scenario validation capped budget.stop_grace_s at 600 (official.go), but row level.fresh-andariel-b-recert-act2b needs 1500 (the Smith runs ~587 s after the Andariel kill, then the Act 2 hop ~107 s; seed 6211 failed on the 600 s window). Unblocks act2bwindow 75506, which does the data edit afterwards. Done when: cap 1800, error text '0 to 1800', test for 1800 pass and 1801 fail.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 cap is 1800 (1801 and negative rejected, 'only with stop_on' kept), test covers the bounds
<!-- AC:END -->
