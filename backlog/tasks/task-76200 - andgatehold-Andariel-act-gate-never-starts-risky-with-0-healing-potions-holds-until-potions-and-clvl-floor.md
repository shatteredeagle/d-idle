---
id: TASK-76200
title: 'andgatehold: Andariel act gate never starts risky with 0 healing potions; holds until potions and clvl floor'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-30T22:05:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-21
dependencies: []
priority: high
ordinal: 69537000
card: "andgatehold"
serves: "player:the hero does not walk into Andariel with no potions"
branch: agent/andgatehold
lane: next
ship: on
evidence: "go test -count=1 -short -p 1 ./internal/plandata ./internal/questboard ./internal/watch; go test ./internal/bot -run 'ActGate|Gate|Quest' (TestActGateHoldReason, TestDeskStartFromGateHold, TestQuestsStandinHeldByGate)"
verified: U
owns:
  - "internal/bot/actgate.go"
  - "internal/bot/actgate_test.go"
  - "internal/plandata/actgates.go"
  - "internal/plandata/actgates.json"
  - "internal/plandata/actgates_test.go"
  - "internal/questboard/desk.go"
  - "internal/questboard/desk_test.go"
  - "internal/questboard/readiness.go"
  - "internal/watch/questsapi.go"
  - "internal/watch/questsapi_test.go"
  - "docs/questboard.md"
  - "release/gates.json"
exclusive: []
contracts: []
result: "merged, not verified live: Andariel Normal rows carry holdPotions 4; below it the chunk carries reason gate_hold (word unchanged, risky) and Desk.StartFrom refuses only the stand-in (X-Board-Caller: standin); a human tap starts at 0 potions. Dead-merc hold stays a reason only (owner question open)."
updated_date: '2026-12-31 02:38'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
G1 Barbarian seed 129494: gate said 'carry 0 healing potions of the 1 the boss wants' 198x and was overridden 173x; the hero walked into Andariel with 0 potions. OWNER DECISION 2026-12-30: the potion hold applies to the BOT only (the cmd/d2scenario board-taps stand-in, header X-Board-Caller: standin, TASK-76210); a human Start tap always works, so the readiness word is NOT lowered. Design: plandata ActGate.HoldPotions (data, Andariel Normal 4) + Holds(h); internal/bot/actgate.go adds reason gate_hold below the line; questboard Desk.StartFrom(quest, chunk, caller) refuses caller standin when the chunk's readiness carries gate_hold (log 'act gate holds the stand-in'); Start = StartFrom with caller "". Dead-merc hold stays out (a reason only; owner question open). Two-build tested, config gates alone.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 With healing potions below holdPotions (4) the Andariel chunk carries gate_hold and the stand-in start is refused with the gate reasons; the word stays risky and a human tap (empty caller) starts at 0 potions; level and gear floors untouched
- [x] #2 Dead-merc hold stays out: the merc stays a reason, not a hold (card result)
- [x] #3 Tested for Sorceress, Paladin and Barbarian (bot) and Sorceress/Barbarian (watch, desk); go test -short ./internal/plandata ./internal/questboard ./internal/watch and ./internal/bot -run ActGate|Gate|Quest; preflight clean; result says merged, not verified live
<!-- AC:END -->
