---
id: TASK-5420
title: 'beltslotlift: belt grade click puts a lifted worn belt back'
status: Done
assignee:
  - live-agent
created_date: '2026-12-07T01:30:00Z'
updated_date: '2026-12-07T01:30:00Z'
labels:
  - bot
  - bug
  - merged-not-verified
  - lane-hero
dependencies: []
priority: high
ordinal: 735110
card: "beltslotlift"
no_milestone: "found by card sorcearned (TASK-5410) on a fresh earned Sorceress run"
branch: agent/beltslotlift
lane: next
ship: on
live_check: "Earned Paladin or Sorceress run; success: no `belt grade: could not move a potion out` with err `did not lift`, and a worn belt is never left on the cursor"
lane_note: "needs-triage: same finding as TASK-2476: in 11 earned logs `belt grade: could not move a potion out` appears 1,241 times with err `belt box N did not lift <potion>`; the card's put-back path for a lifted worn belt is not what fails, the potion box click does not lift"
verified: offline
result: "merged, not verified live: dark: non-default knob town.beltStripClick, no arm runs it; default behaviour unchanged. Earlier result: beltToPack (belt grade and belt layout swaps) clicks lay.Slots[belt], which is the paper-doll belt slot: in d2d that lifts the worn belt. It now remembers the worn belt, and when the click lifts it instead of the potion it clicks again to put it back and returns the usual 'did not lift' error (no cursor item left behind). Sim flag BeltSlotLifts models the d2d behaviour; test TestBeltGradeKeepsTheWornBelt (Sorceress and Paladin) fails on the old code and passes now. Class-agnostic, no data. Not verified live (the put-back click is U in d2d; the lift is V from the lab log). The belt grade swap itself still never moves a potion in d2d (no belt-box click point is known); left as is. Cleanup 2026-12-20: stays Verify with a finding (see TASK-2476)."
evidence: "lab run level.fresh-andariel-sorc-a Sorceress seed 2712 (worker host, lab d2d d7e6d776, bot 0e76c6835), bot log 00:47:41-00:47:46 EST: 'belt grade: could not move a potion out ... belt box 3 did not lift', then 'worn set changed' without body 8 and cursor 25/344 (the Sash), then 'leveler: equip failed Sash -> belt: cursor not empty: hand: no free space in target', 'cursor: could not clear after 6 tries items Sash(L)', 'wp: not usable ... item on the cursor blocks the waypoint panel' and 378 'cursor: stuck' lines in the next 22 minutes (restarts 3 -> 27). The same 'cursor: stuck' storm is in the Paladin 2601 arm A logs of 2026-12-06 (736 and 389 lines). beltToPack has never moved a potion in 18 Paladin and 3 Sorceress earned run logs (0 'repaired' > 0). | 2026-12-24 verifybatch1, tip 8c98abb7e5: P2/S2: 0 'did not lift' and 0 'could not move a potion out' but the swap path was not exercised (it skips as 'this input cannot lift a belt potion'); P1 pin 6c033f5d1 had 27 did-not-lift; absence is not proof here, stays Verify"
owns:
  - "internal/town/beltrepair.go"
  - "internal/town/beltslot_test.go"
  - "internal/town/sim/sim.go"
  - "internal/town/sim/input.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the belt grade swap clicked the paper-doll belt slot, lifted the worn Sash onto the cursor, the full pack and a refused ground drop left it there, and the hero lost its belt and its waypoint use for the rest of the run. Done when: the swap never leaves the worn belt on the cursor, with a test on two classes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 beltToPack puts a lifted worn belt back and reports the swap as failed
- [x] #2 Test with the d2d belt-slot behaviour in the sim, Sorceress and Paladin, failing on the old code
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.

Verify batch 2026-12-24 (verifybatch1, tip 8c98abb7e5): P2/S2: 0 'did not lift' and 0 'could not move a potion out' but the swap path was not exercised (it skips as 'this input cannot lift a belt potion'); P1 pin 6c033f5d1 had 27 did-not-lift; absence is not proof here, stays Verify
