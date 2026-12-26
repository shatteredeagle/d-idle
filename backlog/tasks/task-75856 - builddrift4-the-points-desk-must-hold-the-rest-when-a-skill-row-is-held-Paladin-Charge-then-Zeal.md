---
id: TASK-75856
title: 'builddrift4: the points desk must hold the rest when a skill row is held (Paladin Charge, then Zeal)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-26T00:36:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies:
  - TASK-8330
priority: high
ordinal: 69396000
card: "builddrift4"
no_milestone: "follows builddrift3 75855 (Paladin half of build-drift)"
branch: agent/builddrift4
lane: next
verify: live
verified: offline
result: "merged, not verified live: AutoAllocOnce spends the row of the owner-locked build with confirm (Charge before Zeal, table kept); a row refused by the game's rule (prerequisite, level, max level) holds the later skill rows, stats keep going. Live box open: Earned Paladin arm."
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "an Earned Paladin arm on a pin with the fix: zero 'invariant build-drift' lines with 100+ minute lines"
started: 2026-12-25
owns:
  - "internal/points/autoalloc.go"
  - "internal/points/autoalloc_test.go"
exclusive: []
contracts: []
evidence: go test -count=1 -p 1 ./internal/points ./internal/leveler ./cmd/d2bot; TestAutoAllocSpendsUnsupportedAttackRowInOrder, TestAutoAllocRuleHoldHoldsLaterSkillRows
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Found by the builddrift3 worker (V, Paladin 6210 log, night 2026-12-23-R): at clvl 13 'auto-alloc: held Charge: ... an attack your hero cannot use yet ... Confirm to put the point there anyway', at clvl 14 the desk spent Zeal, so build-drift fires (Charge 0 table 1, Zeal 2 table 1). Cause (V in code): AutoAllocOnce (internal/points/autoalloc.go) appends the held skill to held after d.logHeld and keeps looping to the next step, so a later row takes the point; the Plan itself returns [Charge, Zeal]. Proposed fix (U, not compiled): set a holdRest flag after logHeld in the skill case and skip later skill steps while it is set (stat steps keep going). The hold rule of builddrift 8330 says a point the next row cannot take yet is held, never spent on a later row. Barbarian half fixed by builddrift3 75855 (drift.go). Card 8330 stays Verify until an Earned arm shows zero lines. OWNER DECISION (rework): the SoloLeveling Paladin table is kept; the unattended allocator spends the NeedsConfirm row (Charge) with confirm=true, so that refusal no longer holds the bot path (it stays a guard for humans via SpendSkill/CheckSkill). Only a rule refusal (prerequisite, required level, max level) holds the later skill rows. CFG: none expected.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A rig test through AutoAllocOnce: the Charge-like unsupported-attack row is spent first with confirm, the Zeal-like row next (Paladin plus a second class); a row held by a rule refusal (prerequisite or level) holds the later skill rows, stats still go (two classes)
- [x] #2 The held row is released when the game allows it (the prerequisite or level is met) and the later rows follow in table order; no skill-name literals in Go
- [x] #3 go vet and go test -p 1 ./internal/points ./internal/leveler pass
- [ ] #4 Live check: an Earned Paladin arm on a pin with the fix: zero 'invariant build-drift' lines with 100+ minute lines (live check)
<!-- AC:END -->
