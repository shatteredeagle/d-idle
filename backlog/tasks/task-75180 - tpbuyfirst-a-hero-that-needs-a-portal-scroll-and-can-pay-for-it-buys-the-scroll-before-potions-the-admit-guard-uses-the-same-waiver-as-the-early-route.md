---
id: TASK-75180
title: 'tpbuyfirst: a hero that needs a portal scroll and can pay for it buys the scroll before potions; the admit guard uses the same waiver as the early route'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-20T19:01:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-15
dependencies: []
priority: high
ordinal: 69098000
card: "tpbuyfirst"
branch: agent/board-1220e
lane: next
ship: on
evidence: "'mode-no-exit' and 'campaign stalled' lines in town with 'route guard (no town portal' refusals; shop visits with tp=0 and gold >= kitTPGold"
verified: U
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
result: "not started: card only"
owns:
  - "internal/bot/earlyroute.go"
  - "internal/admit"
  - "internal/town"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
RK6186C (2026-12-20, VOID, 0 Andariel attempts): stalled in town 13:20-13:54 at clvl 20. Gold 3-11, tp 0; waiver fired 54 times (route.brokeWaiveMin=30), then at gold 106 the waiver refused 'can pay' (kitTPGold 100) so the old guard 'no town portal for the underground_passage road' demanded a scroll again, but the shop spent 60 gold twice on 2 Minor Healing Potions (potions before the scroll), tp stayed 0: refusal storm, mode-no-exit 1578 s. SoloLeveling buys the TP in Town.doChores before leaving and never gates roads on it. Change: when a road row demands a portal and the hero has none and gold >= resource.kitTPGold, the shopping order buys the scroll first (data: town shopping order row, find the file); the admit guard (admit.go:180) uses the same waiver as earlyroute.go (earlyroute.go:130-137 and brokeRouteWaived :203). Locate the shop-order file first; widen via the coordinator if it is outside owns. Lane-bot trace 2026-12-20.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Unit: hero at 106 gold, tp 0, a road row demanding a portal: the shop buys the scroll before potions
- [ ] #2 Unit: the admit guard and earlyroute give the same verdict for the same View under the waiver (both paths)
- [ ] #3 Two-build test (Sorceress and one other class); unknown class errors naming it; no class or area ids in Go
- [ ] #4 go vet + go test -p 1 for each changed package; GOOS=windows vet line from AGENTS.md; tools/preflight-local.sh clean
- [ ] #5 LIVE (lane-lab, U until read): arms that repeat the RK6186C shape show no mode-no-exit above 30 virtual minutes and no 'campaign stalled' in town
<!-- AC:END -->
