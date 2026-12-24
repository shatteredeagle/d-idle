---
id: TASK-75545
title: 'bosskitbudget: cap Town Portal spending and keep a boss-kit gold reserve'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-23T13:00:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies:
  - TASK-75434
priority: medium
ordinal: 69298000
card: "bosskitbudget"
no_milestone: "follow-up cards of the amazonboss2 study (TASK-75542)"
branch: agent/bosskitbudget
lane: next
verify: live
verified: U
result: "merged, not verified live. bossKitReserve (bossgold.go) feeds ChorePlan.ReserveGold through mercReserve: during the Andariel kit optional shop buys (tome, spare scrolls, mana) keep one boss kit of gold (healing x kitPotionGold + portals x kitTPGold of the andariel supply profile), and once tpTomeTarget scrolls were bought since the last boss kill the reserve is the whole purse (spare scrolls stop; first scroll and healing still buy). TASK-75434 AC1 (bossRestartHold, needs_gold_farm below one potion plus one scroll) was already on main in bossgold.go; its code is delivered here. No new knob: config_hash unchanged 91c76e41246d."
evidence: "go test -run BossKitReserve|TPBossBought|BossRestartHold ./internal/bot; effcfg --app hash before/after 91c76e41246d; merge 0e40ff9718 of agent/bosskitbudget on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "an earned Amazon arm shows fewer economy-stall lines and TP spend below 20 percent of shop gold"
started: 2026-12-23
owns:
  - "internal/bot/bossgold.go"
  - "internal/bot/bossgold_test.go"
  - "internal/bot/resource.go"
  - "internal/bot/observe.go"
  - "internal/bot/runner.go"
  - "internal/bot/task.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: docs/probes/amazonboss2-cause-2026-12-23.md finding 3 (150,717 gold in shops, 38 percent on TP scrolls, stash 52k to 0). The board door reads gold and scroll count as well as potions (see TASK-75434 bossgold for the purse floor after a retreat; do not duplicate, extend or merge with it) and the boss-kit withdrawal keeps a reserve. Any goal.go wiring is a patch in the report (hot file).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TP restock capped per run or per gold share; boss-kit reserve; tests on two builds
- [x] #2 config_hash effect stated
- [ ] #3 Live check: an earned Amazon arm shows fewer economy-stall lines and TP spend below 20 percent of shop gold (live check)
<!-- AC:END -->
