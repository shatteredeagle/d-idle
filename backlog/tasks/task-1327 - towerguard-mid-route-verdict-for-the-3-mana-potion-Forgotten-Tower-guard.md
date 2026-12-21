---
id: TASK-1327
title: 'towerguard: mid-route verdict for the 3-mana-potion Forgotten Tower guard'
status: Verify
assignee:
  - credit-runner
created_date: '2026-11-29T22:29:00Z'
updated_date: '2026-12-10T18:31:00Z'
labels:
  - bot
  - bot-fix
  - merged-not-verified
  - lane-bot
milestone: m-21
dependencies: []
priority: medium
ordinal: 623000
card: "towerguard"
branch: agent/towerguard
ship: on
evidence: go test ./internal/bot -run TowerGuard on Sorceress and Necromancer fixtures
owns:
  - "internal/task/kitslack_test.go"
  - "internal/bot/routeguard.go"
  - "internal/bot/routeguard_test.go"
exclusive: []
contracts: []
result: "already shipped in potionloop2 (7238f5346): TowerLeaveWhy halves healing and mana floors mid-route; added TestTowerLeaveHalvesTheManaKit (paladin, sorceress; go test ./internal/task). No new knob. Not verified live."
lane: "later"
live_check: "earned Paladin run that enters the Countess dungeon (Forgotten T.) with a 3-mana-potion kit: grep the bot log for the TowerLeaveWhy line; success: the guard does not leave the dungeon on a mana floor that is half the town floor ('route guard: forgotten' lines in andyrecert night 2026-12-18 row F run level.fresh-andariel-b-recert-6140 (Paladin seed 6140, bot tip 6c033f5d1 on main, engine e882f88b, run_label Earned, writes_after_start 0, GREEN) show the entry floors only)."
lane_note: "kept in Verify: live check still wanted: the earned Paladin run only logs the route guard floor lines of the Countess dungeon, not a mid-route leave verdict."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Context: TASK-1325 (sorcstall) gives the road guard's field hops a mid-route verdict (hopGuardWhy, internal/bot/routeguard.go). The tower guard (3 mana potions) still has none, so a low-mana hero closes the Forgotten Tower the same way. Same treatment, build data stays in the plan or class table.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tower guard gets a mid-route verdict: a low-mana hero already in the Forgotten Tower area is not closed out by the guard
- [x] #2 regression test on two classes (Sorceress, Necromancer) with the mana-potion count as a knob or table field, no class check in Go
- [x] #3 knob or data field documented in docs/knobs.md if one is added
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: not verified live
<!-- DOD:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
