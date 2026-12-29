---
id: TASK-76110
title: 'andretreat: align Andariel retreat with SoloLeveling'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-28T23:34:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 69495000
card: "andretreat"
branch: "agent/andretreat"
serves: "bot-pilot"
no_milestone: "owner decisions 2026-12-28"
lane: next
verified: U
owns:
  - "internal/boss/encounter.go"
  - "internal/boss/encounters.json"
  - "internal/boss/run.go"
  - "internal/boss/andretreat_test.go"
  - "internal/boss/decisionlog_test.go"
  - "internal/boss/encclass_test.go"
  - "internal/boss/encounter_test.go"
  - "internal/boss/gametime_test.go"
  - "internal/boss/yield_test.go"
exclusive: []
contracts: []
result: "Andariel rows Sorceress, Necromancer, Barbarian and the unscoped row (Assassin) carry noPercentRetreat (no line, no-potion line or crowd line; yieldLine and stageRetreat skip them); the same rows carry refusePull (refuseMinPotions 1, pullMinTP 1): a hero short of a potion or a TP ends the run with ErrTooWeak (gate class) before the staging portal and restock visit. Paladin and Amazon rows unchanged. Chicken line untouched. Merged, not verified live. No knob default changed."
evidence: "go test -count=1 -p 1 ./internal/boss (TestAndarielRowsPercentRetreat, TestNoPercentRetreatRows, TestDoorGateRefusesWithoutPotionsOrTP); GOOS=windows go vet ./internal/boss; tools/preflight-local.sh"
updated_date: '2026-12-29 17:44'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner 2026-12-28 (drift triage Q15, TASK-75731, docs/research/sl-andariel-retreat-2026-12-24.md): align the Andariel retreat with SoloLeveling: no percent retreat, and fix the real cause (no potions/TP at the door). Done when: the percent retreat rule is gone for the staged boss row, the door gate holds on potions/TP, tested with two classes. The lane lead sets owns.
<!-- SECTION:DESCRIPTION:END -->


## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Percent retreat rule is off for the staged Andariel rows (Sorceress, Necromancer, Barbarian, unscoped)
- [x] #2 Door gate refuses a pull without potions or a town portal, no failing restock visit
- [x] #3 Tested with two classes plus a third
- [ ] #4 Verified live (earned run)
<!-- AC:END -->
