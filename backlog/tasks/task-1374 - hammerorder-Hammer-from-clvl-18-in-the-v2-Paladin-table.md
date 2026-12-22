---
id: TASK-1374
title: 'hammerorder: Hammer from clvl 18 in the v2 Paladin table'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T16:29:00Z'
updated_date: '2026-11-30T16:47:00Z'
labels:
  - bot
  - bot-fix
  - merged-not-verified
milestone: m-26
dependencies: []
priority: medium
ordinal: 648000
card: "hammerorder"
branch: agent/hammerorder
lane: next
owns:
  - "internal/plandata/build-paladin-normal30-v2.json"
  - "internal/leveler/hammerorder_test.go"
  - "internal/power/skilldamage_test.go"
  - "internal/agency/testdata/agreement.json"
exclusive: []
contracts: []
result: "EXP + skills.txt, not verified live; verify: Hammer cast in logs and skill block at clvl 20 shows Hammer > 0. Build-specific: only paladin-normal30-v2 data changed (Holy Bolt moved clvl 20 -> 11, Hammer rows 18-21, Holy Fire 16-17 only); power and agency fixtures follow it."
evidence: "TestPaladinV2HammerFromClvl18 (internal/leveler)"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: the Paladin clone never learned Blessed Hammer: the v2 table filled Holy Fire first and reached Hammer about clvl 28 (docs/research/hammer-nocast-2026-11-30.md). Done when: v2 has 1 Holy Bolt point before clvl 18, Hammer points from clvl 18, hotkey from_clvl 18. Note: unlocks-paladin.json (Blessed Hammer locked until boss:andariel) is deliberately untouched, a separate user decision; until the gate is decided the unlock table may still block the Hammer in the runner.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Holy Bolt 1 point before clvl 18, Blessed Hammer from clvl 18, hotkey from_clvl 18
- [x] #2 plan test: Hammer > 0 at clvl 20 for v2; legacy table unchanged
- [x] #3 unlocks-paladin.json untouched (Andariel gate pending)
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
