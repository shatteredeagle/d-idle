---
id: TASK-1541
title: 'bossquest: the board starts the act boss quest itself when the act gate holds (Andariel first)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-03T04:37:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: medium
ordinal: 709000
card: "bossquest"
no_milestone: "follow-up of the act progression design"
branch: agent/bossquest
lane: next
owns:
  - "internal/plandata/actgates.go"
  - "internal/plandata/actgates.json"
  - "internal/plandata/actgates_test.go"
  - "internal/questboard/"
  - "internal/bot/actgate.go"
  - "internal/bot/actgate_test.go"
  - "internal/bot/questboard.go"
  - "internal/bot/routeguard.go"
  - "internal/task/gate.go"
  - "internal/env/tuning_boss.go"
  - "data/questboard/act1.json"
  - "tools/provingground/scenarios/loadout.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-banked.tsv"
  - "docs/questboard.md"
  - "docs/knobs.md"
  - "docs/contracts/soak-gates.md"
exclusive: []
contracts:
  - "docs/contracts/soak-gates.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Act gate data (actgates.json) with Paladin and Sorceress rows above the 11/10 boss floor
- [ ] #2 Board starts the Andariel quest itself with quests.board on and the gate holding; retry rule capped
- [ ] #3 Proving Ground row loadout.paladin-andariel-board with boss_killed assert
- [ ] #4 Live check: the row run in the lab (not done offline)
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
