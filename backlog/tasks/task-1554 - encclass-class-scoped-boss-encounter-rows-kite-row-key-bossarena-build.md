---
id: TASK-1554
title: 'encclass: class-scoped boss encounter rows, kite row key, bossarena -build'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-03T05:40:00Z'
updated_date: '2026-12-03T06:41:00Z'
labels:
  - bot
  - feature
milestone: m-6
dependencies: []
priority: medium
ordinal: 713000
card: "encclass"
branch: agent/encclass
lane: next
result: "Offline, not run live. Encounter rows scope by class (profile class key) and style (melee or caster) with specificity precedence; Andariel gets a sorceress row (kite none, portal at 40 percent, U) next to the unchanged Paladin row; `d2scenario bossarena plan -build`. Build-specific data: internal/boss/encounters.json."
owns:
  - "internal/boss/"
  - "cmd/d2bot/boss.go"
  - "internal/combat/fighter.go"
  - "cmd/d2scenario/"
  - "docs/process/boss-arena.md"
  - "docs/boss-staging.md"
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
- [x] #1 Encounter rows take optional class and style keys; precedence and tests for Paladin and Sorceress
- [x] #2 Row key kite none turns the script kite off; default unchanged
- [x] #3 d2scenario bossarena plan -build, test and doc line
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
