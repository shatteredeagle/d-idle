---
id: TASK-75180
title: >-
  tpbuyfirst: a hero that needs a portal scroll and can pay for it buys the
  scroll before potions; the admit guard uses the same waiver as the early route
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-20T19:01:00Z'
updated_date: '2026-12-20T22:17:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-15
dependencies: []
priority: high
ordinal: 69098000
card: "tpbuyfirst"
branch: agent/tpbuyfirst
lane: next
ship: on
evidence: "go test -count=1 -p 1 ./internal/admit ./internal/town ./internal/bot; TestRoadKitBuysTheScrollBeforeThePotions (Sorceress, Barbarian; fails with the fix switched off), TestPortalWhyIsTheRoadKitRule, TestAdmitGuardAndEarlyRouteAgreeUnderTheWaiver (Paladin, Sorceress); cleanup 2026-12-20: kept Verify, only the RT6186-RT6188 arms (started 2026-12-20 17:26) contain the code and are still running."
verified: U
result: "merged, not verified live. Cause: potionsFirst (default 1) buys the first scroll only when gold covers price + tpScrollPotions (2) potions, and tpMinGold / no-tome rules also hold it back, while the road guard and the broke waiver say 'can pay' from gold >= kitTPGold: at gold 106 the shop bought two Minor Healing Potions twice (tp stayed 0) and the guard refused every tick (U: the exact gold path of the live run is read from the log, the order is proven by a test that fails without the fix). Fix: a visit whose plan carries the route guard kit (KitHealing > 0) buys the scroll first at gold >= its price (town.roadTPFirst, buyFirstTP road mode); admit.PortalWhy is the one portal rule used by admit.MayEnter and earlyRouteCheck, so both give the same verdict and words under the waiver. Build-specific: none, no class or area id in the code."
owns:
  - "internal/bot/earlyroute.go"
  - "internal/admit"
  - "internal/town"
exclusive: []
contracts: []
live_check: "Arms that repeat the RK6186C shape on a pin with tpbuyfirst (merge 9312f76683): no mode-no-exit above 30 virtual minutes and no campaign stalled in town. Baseline RK6186C: mode-no-exit 158, campaign stalled 4. Waiting on the running arms RT6186-RT6188 (pin fb48b7cfa)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
RK6186C (2026-12-20, VOID, 0 Andariel attempts): stalled in town 13:20-13:54 at clvl 20. Gold 3-11, tp 0; waiver fired 54 times (route.brokeWaiveMin=30), then at gold 106 the waiver refused 'can pay' (kitTPGold 100) so the old guard 'no town portal for the underground_passage road' demanded a scroll again, but the shop spent 60 gold twice on 2 Minor Healing Potions (potions before the scroll), tp stayed 0: refusal storm, mode-no-exit 1578 s. SoloLeveling buys the TP in Town.doChores before leaving and never gates roads on it. Change: when a road row demands a portal and the hero has none and gold >= resource.kitTPGold, the shopping order buys the scroll first (data: town shopping order row, find the file); the admit guard (admit.go:180) uses the same waiver as earlyroute.go (earlyroute.go:130-137 and brokeRouteWaived :203). Locate the shop-order file first; widen via the coordinator if it is outside owns. Lane-bot trace 2026-12-20.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Unit: hero at 106 gold, tp 0, a road row demanding a portal: the shop buys the scroll before potions
- [x] #2 Unit: the admit guard and earlyroute give the same verdict for the same View under the waiver (both paths)
- [x] #3 Two-build test (Sorceress and one other class); unknown class errors naming it; no class or area ids in Go
- [x] #4 go vet + go test -p 1 for each changed package; GOOS=windows vet line from AGENTS.md; tools/preflight-local.sh clean
- [ ] #5 LIVE (lane-lab, U until read): arms that repeat the RK6186C shape show no mode-no-exit above 30 virtual minutes and no 'campaign stalled' in town
<!-- AC:END -->
