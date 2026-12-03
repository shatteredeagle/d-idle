---
id: TASK-1579
title: >-
  andyfix2: settle window for the quest-finished read, SETUP-EQUIPPED Paladin
  run to completion
status: Done
assignee:
  - credit-runner
created_date: '2026-12-03T22:43:00Z'
updated_date: '2026-12-03T23:08:00Z'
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
result: "Fixed: a boss chunk that ends auto is Done when the quest word is Pending (Andariel dead); park policy settle window kept. Verified live (SETUP-EQUIPPED Paladin seed 13, lockstep, writes after start 0): auto-start, kill, Andariel split min 15, 0 deaths, Entered Lut Gholein. Second seed, Sorceress and d2splits compare not done."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Park policy settles before counting done-but-unfinished
- [x] #2 Paladin SETUP-EQUIPPED run to completion reported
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
