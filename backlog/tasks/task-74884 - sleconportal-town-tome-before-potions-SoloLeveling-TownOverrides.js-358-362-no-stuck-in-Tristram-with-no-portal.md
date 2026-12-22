---
id: TASK-74884
title: >-
  sleconportal: town tome before potions (SoloLeveling
  TownOverrides.js:358-362), no stuck-in-Tristram with no portal
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T15:38:00Z'
updated_date: '2026-12-17T23:19:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
  - merged-not-verified
dependencies: []
priority: high
ordinal: 68963000
card: "sleconportal"
no_milestone: "owner priority 1 SL economy"
branch: agent/slecportalcode
lane: now
epic: epic-slecon
verified: "live"
evidence: "the worker host: go test -run TomeFirst ./internal/town (4 tests, Sorceress and Paladin); wider tests per package, see report | See docs/probes/earned-andariel-f6140-2026-12-18.md; run dir andyrecert night-2026-12-18/F/level.fresh-andariel-b-recert-6140 (bot.log read read-only). One run, mechanics exercised, not an A/B of this change alone."
result: "merged, not verified live: new knob town.tomeFirst (default 1, SL order): a hero with no Tome of Town Portal and gold for one buys it before any potion, then a scroll into it, then potions; DELIBERATE DEVIATION from SL TownOverrides.js:358-362 (no potion without a tome even when it cannot pay one): below tpTomeMinGold or without the vendor price the hero keeps potionsFirst so a poor hero never deadlocks; the tome then comes from the first junk sale once the loot flip (loot.lowGoldBelow 25000, minValuePerCell 10) is on. Not class-specific; knob in internal/env/tuning_town.go | Closed Done 2026-12-20 (bclean-verify8): verified in an earned run, earned run F 6140: bot.log 'shop: bought Tome of Town Portal' at 350 gold with 200 left, before potion buying (tome first default)"
owns:
  - "internal/town/basicsfix.go"
  - "internal/town/shop.go"
  - "internal/env/tuning_town.go"
  - "docs/knobs.md"
  - "internal/town/sleconportal_test.go"
  - "internal/town/town_test.go"
  - "internal/town/seed_test.go"
  - "internal/town/manarestock_test.go"
  - "internal/town/packbuffer_test.go"
  - "internal/town/stagescroll_test.go"
exclusive: []
contracts: []
---

## Description

owns widened, approved by the coordinator 2026-12-17 (the five existing town test files get one line each, TomeFirst = 0 with a comment, no assertion weakened).


owns widened, approved by the coordinator 2026-12-17 (the first guess internal/town/acts.go was wrong; the tome and scroll order lives in basicsfix.go and shop.go, the knob in tuning_town.go; docs/knobs.md is regenerated; the new test file is internal/town/sleconportal_test.go).


<!-- SECTION:DESCRIPTION:BEGIN -->
Fable row 5; ours knobs.md:182,225 (potions first, tome from 450 gold). Find the real owning file under internal/town and widen owns with the coordinator's OK first.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tome of town portal is bought before potions; a hero never stands in town without a portal when it can afford one; two-build test
<!-- AC:END -->
