---
id: TASK-1579
title: 'andyfix2: settle window for the quest-finished read, SETUP-EQUIPPED Paladin run to completion'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-03T22:43:00Z'
labels:
  - bot
  - bot-fix
dependencies: []
priority: medium
ordinal: 723000
card: "andyfix2"
no_milestone: "follow-up of andyfix"
branch: agent/andyfix2
lane: next
owns:
  - "internal/bot/questboard.go"
  - "internal/questboard/state.go"
  - "internal/questboard/state_test.go"
  - "internal/bot/questboard_goal_test.go"
  - "docs/probes/andariel-setup-equipped-2026-12-03.md"
  - "docs/probes/test-characters.md"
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
- [ ] #1 Park policy settles before counting done-but-unfinished
- [ ] #2 Paladin SETUP-EQUIPPED run to completion reported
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
