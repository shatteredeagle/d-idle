---
id: TASK-1497
title: 'hireactor: dark merc rehire hire actor and wiring'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-02T06:31:00Z'
updated_date: '2026-12-02T11:50:00Z'
labels:
  - bot
  - feature
  - dark
milestone: m-15
dependencies: []
priority: medium
ordinal: 697000
card: "hireactor"
branch: agent/hireactor
lane: next
ship: dark
owns:
  - "internal/d2dmerc/"
  - "cmd/d2bot/mercwire.go"
  - "cmd/d2bot/mercrehire_test.go"
  - "docs/merc-rehire.md"
exclusive: []
contracts: []
knob:
  - "merc.rehireRatio"
result: "d2dmerc.Hirer (text-matched hire line, never resurrect, price re-read, gold and merc proof) and mercwire rehireStep behind merc.rehireRatio (default 0, dark). Production Rows reader is nil so it is inert until a window reader exists. Tests: go test -p 1 ./internal/d2dmerc ./cmd/d2bot. Not verified live; checklist in docs/merc-rehire.md."
evidence: "TestHireClicksHireNotResurrect, TestRehireStep (Sorceress and Paladin); log line merc: hired"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Hirer clicks the hire line by text, never resurrect, tests for Sorceress and Paladin
- [x] #2 mercwire rehireStep only acts with merc.rehireRatio > 0 and a row reader
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
