---
id: TASK-1611
title: 'smithfix: the Smith boss run no longer bounces out of the Barracks on arrival'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-04T05:04:00Z'
labels:
  - bot
  - bot-fix
dependencies: []
priority: medium
ordinal: 730000
card: "smithfix"
no_milestone: "follow-up of cainfix4 (milestone m-16) on the same branch family"
branch: agent/smithfix
lane: next
verify: live
owns:
  - "internal/nav/mouthgate.go"
  - "internal/nav/offlevel_test.go"
  - "internal/combat/target.go"
  - "internal/combat/fighter.go"
  - "internal/combat/offlevel_test.go"
  - "internal/combat/fight.go"
  - "internal/d2dworld/world.go"
  - "cmd/d2scenario/tap.go"
  - "cmd/d2scenario/tap_test.go"
  - "cmd/d2scenario/run.go"
  - "internal/scenario/scenario.go"
  - "internal/combat/reach.go"
  - "docs/probes/smithfix-2026-12-03.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Cause of 'boss: left the route or arena' in the Smith chunk found and tagged
- [ ] #2 Fix with offline tests (two classes where class-dependent)
- [ ] #3 Resume from the Cain snapshot reaches the Smith split, EARNED, writes after start 0 (verified live)
- [ ] #4 Earned Paladin resumed toward Andariel; stop reason noted
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Tests run and named in result: (the exact commands)
- [ ] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [ ] #3 Docs of the area updated (or: no doc change needed, say why)
- [ ] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
