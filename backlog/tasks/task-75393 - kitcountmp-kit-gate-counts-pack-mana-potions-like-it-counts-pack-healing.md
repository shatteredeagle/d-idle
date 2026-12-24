---
id: TASK-75393
title: 'kitcountmp: kit gate counts pack mana potions like it counts pack healing'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-22T17:28:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 69232000
card: "kitcountmp"
no_milestone: "bot fix from the kitgaterecheck probe, no initiative"
branch: agent/kitcountmp
lane: next
verify: live
verified: U
result: "kitRead counts belt plus pack mana via supply.Count.Mana (6 lines, no struct change); two-build test Sorceress and Paladin; merged, not verified live"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "lane-lab arm group: kitgate-trip lines whose reason is mana potions 0/N while the pack holds mana (minute row packMP>0) drop to 0; needs_potions kit trip cap reached per arm not above control; deaths per arm not above control"
owns:
  - "internal/bot/kitgate.go"
  - "internal/bot/kitgate_test.go"
exclusive: []
contracts: []
evidence: "go test -p 1 ./internal/bot -run Kit (TestKitCountsPackMana fails without the change); full package on the worker host; merge 437a025452 of agent/kitcountmp on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: docs/probes/kitgate-recheck-2026-12-22.md claim 3: kitRead (internal/bot/kitgate.go) sets MP from the belt only while HP adds pack stock, and the shop and route guard count pack mana (supply Count.Mana, manapack). When belt repair cannot free a mana column the kit trip fires, the shop says not needed, and the trip cap holds the hero. Done when: kitRead counts pack mana and the test passes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 kitRead counts belt plus pack mana (supply Count.Mana) so a hero with mana in the pack makes no kit trip for mana
- [x] #2 Two-build test (Sorceress and Paladin): pack mana 4, belt mana 0 makes no mana kit trip; no mana anywhere still does
- [ ] #3 Live check: lane-lab arm group: kitgate-trip lines whose reason is mana potions 0/N while the pack holds mana (minute row packMP>0) drop to 0; needs_potions kit trip cap reached per arm not above control; deaths per arm not above control (live check)
<!-- AC:END -->
