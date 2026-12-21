---
id: TASK-53601
title: 'w-rogue: name the gate when the free Rogue claim is blocked'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T03:29:00Z'
updated_date: '2026-12-15T20:55:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-21
dependencies: []
priority: medium
ordinal: 52901000
card: "w-rogue"
branch: agent/w-rogue
lane: next
verified: U
evidence: "merged via queue #2895 (commit 20d7215, 2026-12-11); not verified live"
live_check: "earned drain night: bot.log line 'merc: free rogue claim blocked' carries a gate=<reason>; success = the reason names the blocking gate (the line is already emitted in runs in progress; close from the finished run record)"
owns:
  - "internal/bot/leveling.go"
  - "internal/bot/runner.go"
  - "internal/bot/roguclaim_test.go"
  - "cmd/d2bot/burialword_test.go"
exclusive: []
contracts: []
result: "rogueClaimStep now logs the gate that blocks it (merc: free rogue claim blocked, gate=...); cause of run F is U: the quest word path reads cleared for 0x2012 through the real reader (test), so the blocking gate must come from the log line in the next run. Not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 claim step logs the blocking gate
<!-- AC:END -->

Backlog cleanup 2026-12-20 (bclean-verify5): stays Verify, lane next. Live check: earned drain night: bot.log line 'merc: free rogue claim blocked' carries a gate=<reason>; success = the reason names the blocking gate (the line is already emitted in runs in progress; close from the finished run record)
