---
id: TASK-76200
title: 'andgatehold: Andariel act gate never starts risky with 0 healing potions; holds until potions and clvl floor'
status: Proposed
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
evidence: "log 'act gate unmet' holds at potions 0; no 'allowed: risky' start with 0 potions; go test ./internal/bot -run ActGate"
verified: U
owns:
  - "internal/bot/actgate.go"
  - "internal/bot/actgate_test.go"
exclusive: []
contracts: []
result: "not started: card only, scoped by lane-bot; not verified live."
partial: true
partial_reason: "card only; code not started"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
G1 Barbarian seed 129494 (docs/barbswarm.md on agent/barbswarm, lane-hero): gate said 'carry 0 healing potions of the 1 the boss wants' 198x and was overridden 173x by the margin-wall risky path; the hero walked into 17 adds with 0 potions, ~165 failed attempts. Scope: potions 0 holds the Andariel chunk (word not startable by the board-taps stand-in) until potions >= 4 and the level/gear floor. OPEN FOR OWNER: also holding on a dead merc contradicts owner direction 2026-12-06 (dead merc never holds the boss by itself, actgate.go comment); that part waits for the owner's word. Two-build tested, config gates alone.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 applyActGates/gateOverWall: with healing potions 0 the Andariel chunk is held (not risky-startable) until potions >= 4; the level and gear floor stay as the row says
- [ ] #2 Dead-merc hold only after the owner reverses the 2026-12-06 direction; otherwise the merc stays a reason, not a hold (documented in the card result)
- [ ] #3 Tested for Sorceress and Paladin and one more build; go test -count=1 -short -p 1 ./internal/bot -run ActGate; preflight clean; result says merged, not verified live
<!-- AC:END -->
