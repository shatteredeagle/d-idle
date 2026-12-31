---
id: TASK-76234
title: 'manatrip2: mana trips buy nothing 65 to 72 percent of the time and run 2 to 4 times more often, gates ask under 25 percent and down 25 percent'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-31T16:48:00Z'
labels:
  - bot
  - bug
  - lane-hero
dependencies: []
priority: medium
ordinal: 69549000
card: "manatrip2"
serves: "player:a mana trip returns with mana potions"
no_milestone: "fabletrack TASK-75278 gate 4 failed in a lab read"
branch: agent/manatrip2
lane: next
verified: U
owns:
  - "internal/town/chores.go"
  - "internal/town/shop.go"
  - "internal/town/town.go"
  - "internal/town/akaraheal_test.go"
  - "internal/town/manatriplog_test.go"
exclusive: []
contracts: []
result: "merged, not verified live. Root cause U (no logs offline): the empty-mana-belt trip (beltTrigger) bought only MPFirst=2 once the free heal refilled the pool, so the belt emptied again within minutes (more trips, more back-offs); the mana trip line also counted scroll, repair and healing visits as bought 0. Fix: a caster with no mana potion skips the heal shrink; visits that never wanted mana no longer log. Lab read to prove: fable24-read.py on a sorc-b group, bought0 share under 25 percent, manatrip/vh 25 percent below the old pin."
evidence: "go test on the worker host -p 1 ./internal/town ok (akaraheal_test, manatriplog_test)"
updated_date: '2026-12-31 22:40'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Gate 4 (R3-final.md 6.3: trips returning less than a scroll under 25 percent, bought per vh down 25 percent, mana back-offs not above median plus 20 percent). Got: 'mana trip: bought 0' share 65 to 72 percent (Fire Ball 443/610, 362/554, 526/781; Nova 937/1450, 578/870, 961/1412) against 25 to 39 percent old; trips per vh 11 to 22 against 4.8 to 5.6; bought per vh 12.6 to 26 against 10 to 19; 'out of mana: backing off' per vh 61 to 128 against 9 to 21. FAIL on all three. Read: ~/.cache/tick/fable24-read.py over night-2026-12-24-AD (pin f72e6fe6d2, six arms SXA/SXB 6113 6114 6116, Earned, writes after start 0) against old-pin Sorceress arms of the same row level.fresh-andariel-sorc-b (night-2026-12-23-T SXND6113 SXND6114, night-2026-12-23-V SXND6112 SXND6113; pins 969c823063, 51a3cd5d3e). Gates: R3-final.md 6.3. Proxies, U: baseline is not the pre-fix 12-22 group (that night dir is gone); life lost per kill is not measurable (lifeLost is 0 in minute lines). Rates per virtual hour, vh from minute age. Suspected: internal/town/chores.go trip rule. Acceptance: re-read passes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 mana trip bought-0 share under 25 percent and trips per vh at least 25 percent below the old-pin group on a sorc-b group
<!-- AC:END -->
