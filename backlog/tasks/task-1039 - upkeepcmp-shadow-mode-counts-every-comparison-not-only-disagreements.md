---
id: TASK-1039
title: 'upkeepcmp: shadow mode counts every comparison, not only disagreements'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-27T07:54:00Z'
updated_date: '2026-11-27T08:23:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-21
dependencies: []
priority: medium
ordinal: 502000
card: "upkeepcmp"
lane: next
verified: offline
result: "merged, not verified live: offline: shadow comparison counters behind combat.deliveryUpkeep mode 1, offline tests only. Earlier result: With combat.deliveryUpkeep at 1 every shadow comparison of the buff, aura, minion, mark and stance drivers is counted with its agreements, and the minute line carries upkeep=kind:agree/cmp while the knob is on. Offline tests only; not verified live. closecards3 Remaining (live): #4 need the live game, a browser or a worker-host run; not verified here. Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: live sandbox Paladin minute line shows aura comparisons. Backlog cleanup 2026-12-20 (bclean-verify1): stays Verify, the only open item is the live check named in live_check."
evidence: "merged on origin/main; offline tests named in the result; no live run (board-drift-1229c)"
partial: true
partial_reason: "closed as merged, not verified live (board-drift-1229c): the unticked box needs a live or earned run, tracked in docs/live-checks.md"
owns:
  - "internal/combat/upkeepcmp.go"
  - "internal/combat/upkeepcmp_test.go"
  - "internal/combat/aura.go"
  - "internal/combat/fighter.go"
  - "internal/combat/mark.go"
  - "internal/combat/minions.go"
  - "internal/combat/stance.go"
  - "internal/bot/upkeepkv.go"
  - "cmd/d2bot/adapters.go"
  - "internal/bot/observe.go"
exclusive: []
contracts: []
live_check: "sandbox Paladin with combat.deliveryUpkeep 1: success = the minute line carries upkeep=aura:agree/cmp counters"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Live: 0 upkeep shadow lines in 15 min on a Paladin could not tell agree from never compared. Done when every shadow comparison is counted on the minute line.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 mode 1 counts cmp and agree per driver kind (buff, aura, minion, mark, stance)
- [x] #2 minute line carries upkeep=kind:agree/cmp only when combat.deliveryUpkeep is non-zero
- [x] #3 test: Paladin aura up counts aura comparisons all agreeing; Sorceress counts none; mode 0 no field
- [ ] #4 live: sandbox Paladin minute line shows aura comparisons
<!-- AC:END -->
