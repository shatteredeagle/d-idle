---
id: TASK-1449
title: 'sorcmerc: reach-level hero claims the free Rogue after Blood Raven'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T07:52:00Z'
updated_date: '2026-12-01T08:33:00Z'
labels:
  - bot
  - bot-fix
  - merged-not-verified
milestone: m-26
dependencies: []
priority: medium
ordinal: 677000
card: "sorcmerc"
branch: agent/sorcmerc
lane: next
owns:
  - "internal/bot/leveling.go"
  - "internal/bot/runner.go"
  - "internal/bot/roguclaim_test.go"
  - "docs/research/sorceress-merc-2026-12-01.md"
exclusive: []
contracts: []
result: "Verdict BUG: reach_level never claims the free Rogue (the claim exists only in the campaign layer); rogueClaimStep added, two-class test; offline only, not verified live"
evidence: "docs/research/sorceress-merc-2026-12-01.md (proof log: no merc claim line, quest word cleared)"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: the Sorceress proof runs never had a merc (stall doc F8). Done when: the leveling loop claims the free Rogue after Blood Raven (ADR 0006).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Verdict and evidence in docs/research/sorceress-merc-2026-12-01.md
- [x] #2 rogueClaimStep claims the free Rogue in the leveling loop; tests with two classes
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
