---
id: TASK-75265
title: 'leavefall: a leave verdict that cannot run falls to the next rung'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-21T07:54:00Z'
updated_date: '2026-12-21T16:05:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies: []
priority: medium
ordinal: 69150000
card: "leavefall"
no_milestone: "architecture review NOW set (owner approved 2026-12-20)"
branch: agent/lab-cards-2026-12-22c
lane: next
ship: on
evidence: "go test -count=1 -p 1 ./internal/combat/... ./internal/resource/... (TestLeaveFall, TestLeaveFallNoRepeat, TestPotionlessRetreatThenPortal); go vet; GOOS=windows go vet ./internal/combat"
verified: U
live_check: "lane-lab reads: no repeated unexecuted leave verdicts in the next arm group; deaths per arm not above control"
result: "merged, not verified live. A leave verdict that cannot run (cast refused by the portal guard of any mode, no step away) is no longer returned; crowdDecide, the arrival rule and the softcore potionless abandon fall to drink, step away or fight on in the same look. No new knob. lane-lab group read 2026-12-22 on the old-pin lightning arms (row level.fresh-andariel-sorc-b-recert, pin acbdbb7324, seeds 6113 6114 6116, ages 2175/2043/2194, no pauses; raw panel and counters in the lab group read file): no leave-fall or next-rung log counter exists in these logs (0 lines in all three arms): no live evidence for this card from this group; needs a log line or counter from the worker."
owns:
  - "internal/combat/safety.go"
  - "internal/combat/fighter.go"
  - "internal/combat/safety_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
R3 section 5.1 card 5 and 4.1 item 2 (Sonnet, M, behaviour). Why: the hero chose crowd-retreat and crowd-abandon with an empty tome and an empty belt and repeated the verdict (V RN6181 log), and E9 counts 151 drink-against-leave disagreements per arm (evidence E9-emitters-arbiter.md; E4-failures.md for the stall). Metric: repeats of one safety verdict with no executed action (target at most 2) and the stall invariant count from stallinv; gate in R3 section 6.3. Seam: the guard that calls it is bot code (internal/bot/loop.go); this hero card lands first and leaves main green alone; any wiring is a separate bot card. Freeze rule (R3 5.5): no new knob; any knob this card adds needs a named failure, the panel metric it moves, and a removal date at most 14 days out (knob becomes a constant or the card is reverted). Behaviour card: one behaviour change per arm group, read on its own lightning group; until an earned reading it is merged, not verified live. Removal line: no knob is added; if the rig test does not move the metric at the first reading, revert within 14 days.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 When a leave action cannot run (no scroll and tome empty, or the portal guard refuses), the decider returns the next rung in the same look: drink if the belt has a potion, else step away or keep fighting, else leave the game at the chicken line
- [x] #2 Rig of the RN6181 state (life 66 percent, belt 0, tome 0, 13 hostiles) gives an action inside 5 virtual s and no verdict repeated more than twice; tests cover the Sorceress and the Paladin (two builds, builds are data)
- [ ] #3 Reading: R3 section 6.3 behaviour gate on one lightning group (live box; may stay open, card closes as merged, not verified live)
<!-- AC:END -->
