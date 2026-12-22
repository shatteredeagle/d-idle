---
id: TASK-75348
title: 'andygate: Sorceress road life floor 100 on the Underground Passage lower it so the Fire Ball Sorceress reaches Andariel'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-22T13:35:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: high
ordinal: 69211000
card: "andygate"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/andygate
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "level.fresh-andariel-sorc-b, seeds 2 fresh unregistered-before-run, zero writes after start: the log shows a 'boss decision boss=andariel' line (or a boss run line) before clvl 17"
owns:
  - "internal/plandata/admission.json"
  - "internal/plandata/admission_test.go"
  - "docs/probes/andygate-fire-row-2026-12-22.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: docs/probes/andygate-fire-row-2026-12-22.md (V from the arm log). The Fire Ball Sorceress (build sololeveling_sorceress_leveling) has max life 49 at clvl 10 and 55 at clvl 12; the road row underground_passage (admission.json:9) wants max life 100 for casters, so every one of 40 quest starts parked at 'Go to Catacombs level 4' (route_closed) and zero boss decisions were made. Nova (sololeveling_sorceress_start) has 95-101 at clvl 8. SoloLeveling has no such floor (gates synthesis). Done when the data row and test are in; live box proves the first Andariel decision. Not in this card: the clvl 17+ potion/kit loop (doc section 3).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 admission.json: underground_passage caster minMaxLife lowered from 100 to 0 (key removed for caster; melee 180 untouched), evidence note cites docs/probes/andygate-fire-row-2026-12-22.md
- [ ] #2 admission_test.go: a Sorceress with max life 50 and clvl 10, kit met, is admitted to areas 10 and 5; the same hero is still refused below minLevel caster 8; a Paladin keeps the melee 180 floor (two classes)
- [ ] #3 go test -p 1 ./internal/plandata ./internal/admit ./internal/bot green, tools/preflight-local.sh clean
- [ ] #4 Live check: level.fresh-andariel-sorc-b, seeds 2 fresh unregistered-before-run, zero writes after start: the log shows a 'boss decision boss=andariel' line (or a boss run line) before clvl 17 (live check)
<!-- AC:END -->
