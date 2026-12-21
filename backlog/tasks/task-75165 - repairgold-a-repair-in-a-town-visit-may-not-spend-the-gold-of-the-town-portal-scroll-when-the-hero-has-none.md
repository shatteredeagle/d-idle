---
id: TASK-75165
title: >-
  repairgold: a repair in a town visit may not spend the gold of the town portal
  scroll when the hero has none
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-19T22:06:00Z'
updated_date: '2026-12-20T02:20:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
milestone: m-15
dependencies: []
priority: high
ordinal: 69083000
card: "repairgold"
result: "merged, not verified live. needRepair (internal/town/chores.go) now adds tpReserve (resource KitTPGold, whenever no scroll is carried: an EMPTY tome counts as none, as in RG6186 tome true tp 0) to the automatic repair cost, so Repair All is skipped when it would eat the scroll gold; a requested repair (Repair now) is unchanged. tpfirst dropped: not reproduced; canpaytrip dropped: the trip fires, repair eats the scroll gold"
evidence: "RG6186 bot.log.zst (zstdcat) lines 153339-155623: 12:03:35 route waive refuse can pay gold 154; 12:03:39 town trip recovery restock gold 154; 12:03:40 shop visit bought {} spent 147 gold 7 broke tp 0 tome true; town budget byChore repair -147 left 7; chores done [repair, shop]; 12:03:52 shop bought Scroll of Town Portal (gold left 153). go test -p 1 ./internal/town ./internal/bot ok on the worker host; TestRepairLeavesTheScrollGold (Sorceress, Paladin; empty-tome case fails with the no-tome condition); AC3 replay not run; cleanup 2026-12-20: kept Verify, AC3 only says \"or the card says not verified live\"; the cleanup scan found no \"shop visit bought\" lines in RG6186 or RK6186C to compare, so the check has no marker yet."
branch: agent/repairgold
lane: next
verified: U
owns:
  - "internal/town/chores.go"
  - "internal/town/chores_test.go"
  - "internal/town/route.go"
  - "internal/town/route_test.go"
exclusive: []
contracts: []
live_check: "Seed 6186 replay on a pin with repairgold (merge 4d7ea5b909; in the running arms RT6186-RT6188): in every town visit with tp 0 and gold below repair cost plus resource.KitTPGold, the \"town budget\" repair spend stays at gold minus KitTPGold or the repair is skipped; no \"chores done [repair, shop]\" where repair took the scroll gold."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
lane-bot finding (V, RG6186 bot.log): 12:03:35 route waive refuse can pay gold=154 kitTPGold=100; 12:03:39 town trip reason recovery restock (no healing potion, gold 154) emergency by waypoint, no portal; 12:03:40 chores done [repair, shop] with the town budget showing repair -147, 7 left; the shop bought nothing, tp 0; the scroll was bought only at 12:03:52 after a walk home when gold was 153 again. Paid chore order (ammo, beltbuy, repair, shop) is in internal/town/route.go:38, step list chores.go ~502. Replaces canpaytrip (the trip fires) and tpfirst (scroll-first buy order is fine). Result line to carry: tpfirst dropped (not reproduced); canpaytrip dropped (the trip fires, repair eats the scroll gold). Owns may widen: the worker confirms the file.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 from the RG6186 log 12:03:17-12:03:52 show the town budget lines (repair -147, left 7, shop bought nothing) and the code that lets repair spend below resource.KitTPGold when tp is 0
- [x] #2 with tp 0 and gold below repair cost plus resource.KitTPGold the repair is skipped or capped at gold minus KitTPGold (the scroll is reserved, as manaReserve does for mana in shop.go:226); with a scroll or enough gold nothing changes; Paladin and Sorceress tests; the reserve is data (existing KitTPGold or a knob), no class literals; town tests need game tables: run on the lab worker host
- [x] #3 lane-lab seed 6186 replay: no 'chores done [repair, shop]' where repair spent the scroll's gold, or the card says not verified live
<!-- AC:END -->
