---
id: TASK-74355
title: 'land019zero: raw gate zero floor test for the past30c bands'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-13T01:00:00Z'
labels:
  - bot
  - chore
  - lane-bot
dependencies: []
priority: medium
ordinal: 68732000
card: "land019zero"
no_milestone: "0.1.9 stack landing (land019, owner go 2026-12-12)"
branch: agent/land019-p7
lane: next
verified: offline
evidence: "merged via queue #3161 (commit 0f60479, 2026-12-13); not verified live. Closed 2026-12-20 (backlog cleanup verify6): dev-tool or test-data change proven offline (golden/knob/band tests on main)"
owns:
  - "internal/plandata/farmband_zerofloor_test.go"
exclusive: []
contracts: []
result: "internal/plandata farmband_zerofloor_test.go from past30c 48040e8c9: a raw gate minimum of zero stays a real floor, only Displayed gates read zero as unset. Package tests green locally at nice 19 on the worker host; offline only, not verified live. Closed Done 2026-12-20 (verify6): verified offline, needs no further live check."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 piece tests green on the worker host
<!-- AC:END -->
