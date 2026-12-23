---
id: TASK-75268
title: 'manatripgate: mana trip fires on the SoloLeveling rule, old 60 gold gate deleted'
status: "Verify"
assignee:
  - credit-runner
created_date: '2026-12-21T07:56:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies:
  - TASK-75247
priority: medium
ordinal: 69153000
card: "manatripgate"
no_milestone: "architecture review NOW set (owner approved 2026-12-20)"
branch: "agent/board-1223c"
lane: next
ship: on
evidence: "go test -count=1 -p 1 ./internal/town (TestManaTripIsTheEmptyBeltRule, Sorceress, Paladin, Barbarian); live: panel2 reading not done"
live_check: "one lightning group on panel2, 14 days: trips per vh, scroll gold bought per vh, share of scroll trips returning less than a scroll (43 percent now); deaths per arm not above control"
partial: true
partial_reason: "box 3 is the live reading on one lightning group (panel2, 14 days); code and offline tests merged"
verified: U
result: "merged, not verified live. Premise verified: chores.go mana trip was count based (belt+pack below max(tripMinMPPotions 1, MPFirst 2 raised for ManaNeed>=2 at clvl>=8 and gold>=60, old chores.go:99-108) plus a belt-column trip; no 500 gold, clvl 3 or tome clause. With town.beltTrigger 1 (default) it now fires only on zero mana in belt and pack, clvl>=3, gold>500, tome (SoloLeveling MiscOverrides.js:310,328-343); MPFirst raise, 60 gold clause and mp belt-column trip deleted; no new knob. Kit gate in internal/bot/kitgate.go already min 1 (bot lane, untouched). lane-lab group read 2026-12-22 on the old-pin lightning arms (row level.fresh-andariel-sorc-b-recert, pin acbdbb7324, seeds 6113 6114 6116, ages 2175/2043/2194, no pauses; raw panel and counters in the lab group read file): no mana-trip counter or 'kit trip cap reached' line in these three arms (0 lines): no live evidence for this card from this group."
owns:
  - "internal/town/chores.go"
  - "internal/town/chores_test.go"
  - "internal/town/manarestock_test.go"
  - "docs/contracts/town-basics.md"
exclusive: []
contracts: []
verify: "live"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
R3 section 5.1 card 11 and 4.1 item 4 (Sonnet, S, behaviour). Why: our mana trip fires under 2 potions with a 60 gold gate (S E10; R2 read internal/town/chores.go:99-108), and 43 percent of scroll trips return less than a scroll (S E8; evidence E10-supply-sheet.md, E8-trips-scrolls.md). Owner rule: follow SoloLeveling unless proven bad. Metric: mana potions bought per virtual hour and share of trips that return less than a scroll (43 percent now), read on panel2. Needs panel2 (TASK-75247). Freeze rule (R3 5.5): no new knob; any knob this card adds needs a named failure, the panel metric it moves, and a removal date at most 14 days out (knob becomes a constant or the card is reverted). Behaviour card: one behaviour change per arm group, read on its own lightning group; until an earned reading it is merged, not verified live. Removal line: net minus one lever: the 60 gold gate is deleted in this card; no knob is added. Contract town-basics changes only if it names the rule (this card owns it).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The mana trip fires on SoloLeveling's three conditions (zero mana potions in the belt, purse above 500, a tome); the old 60 gold gate is deleted in the same card
- [x] #2 Two-build unit test (Sorceress and one other class); town tests need the game tables on the worker host
- [ ] #3 Reading: R3 section 6.3 gate on one lightning group (live box)
<!-- AC:END -->
