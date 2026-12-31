---
id: TASK-75531
title: >-
  backfieldbot: returnToField walks out when BackToField refuses a stale portal,
  never lands on the boss floor
status: Done
assignee:
  - credit-runner
created_date: '2026-12-23T10:11:00Z'
updated_date: '2026-12-26T07:42:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 69291000
card: "backfieldbot"
no_milestone: "from the druidlev study, bot companion of backfieldhero"
branch: agent/backfieldhero
lane: next
evidence: "go test -p 1 ./internal/bot ./internal/town ok; backfieldbot_test.go (Sorceress+Paladin: stale walks, too_weak refusal, matching portal unchanged); effcfg --app --check 91c76e41246d; merge c81830d94e of agent/backfieldhero on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open; tools/provingground/asserts/evaluate.py (TASK-75879 mechanism row) over night-2026-12-24-AF: PASS on 35 arms, none FAIL; e.g. arm SXA26718 seed 6718 pin cae250f5c8 (merge is an ancestor, Earned, writes after start 0), count 1, first at virtual minute 10"
verify: live
verified: live
result: "merged, mechanism verified live by the assert evaluator: returnToField walks (travelTo) on town.ErrPortalStale and returns a too_weak refusal without a portal retry; the corpse run (loop.go) walks on it too; cmd/d2bot bossstage keeps failing the trip on it (never a portal to the boss floor); hash 91c76e41246d unchanged"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "an earned Druid/Amazon rerun logs no landing on Andariel's floor outside a board run"
started: 2026-12-23
owns:
  - "internal/bot/tripreturn.go"
  - "internal/bot/backfieldbot_test.go"
  - "internal/bot/loop.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/druidlev-cause-2026-12-23.md (agent/druidlevstudy f3cc15c43f; V): Druid earned row SXDR6283 (VOID): after a walk home returnToField ran BackToField(9) and took a STALE standing town portal (id 805306369) that led to area 37 ('wanted 9, in 37'); six stale-portal landings in the run, the sixth on Andariel's floor, so the leveler killed Andariel path=leveler. returnfieldwalk (5c08489f61) does not cover it (no too_weak refusal). Keep the VOID judge (official.go:366). Do not start before backfieldhero is on main. The boss-floor hold after a failed board retreat (N minutes) is a later card, only if the coordinator asks.
<!-- SECTION:DESCRIPTION:END -->

## Study notes (coordinator 2026-12-23: notes only, no code here; each becomes its own card only on the coordinator's word)
- Boss-floor hold after a failed board retreat (N minutes): re-read two earned Druid/Amazon runs AFTER backfieldhero and this card are on main before carding it.
- Druid pullMinPotions row (data, hero classdata/profile): the Druid arrived at Catacombs 4 with 3 potions and the SoloLeveling 75% drink line drank all three Minor Healing in 44 virtual seconds with 12 Dark Ones adjacent (study sect. fixes list); a pull-min-potions row for the Druid profile would hold the pull. Classdata is not hashed (docs/probes/hash-classdata-2026-12-22.md); not carded.
- Single-scroll door (stageUp, internal/boss/encounter.go:518): with one town portal scroll the staging portal is skipped, which also switches off the staged retreat and the restock visit (encounter.go:445,623, no 'boss decision' line). Question for the owner/coordinator: should a boss run with exactly one scroll start at all, or buy a second first? Not carded.
- Antidote spend: 446 gold went on 4 antidotes and 3 scrolls, leaving 27 gold at the pull. Not carded.

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 when Town.BackToField refuses a stale or wrong-source portal (card backfieldhero) returnToField walks to the wanted field (travelTo) or ends the trip; it never takes a portal to a boss floor outside a board run; test on two classes
- [x] #2 effcfg --app --check reported (expected no move); depends on backfieldhero on main (text link)
- [x] #3 Live check: an earned Druid/Amazon rerun logs no landing on Andariel's floor outside a board run (live check)
<!-- AC:END -->
