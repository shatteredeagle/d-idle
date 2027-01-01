---
id: TASK-76281
title: 'povchurn: poverty town-churn breaker (unaffordable kit, no portal: stop the leave-panic-return loop)'
status: Verify
assignee:
  - credit-runner
created_date: '2027-01-01T16:45:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: high
ordinal: 69559000
card: "povchurn"
serves: "player:barbarian-g1"
no_milestone: "follow-up of the Barbarian G1 churn verdict"
branch: agent/povchurn
lane: next
verify: live
verified: U
result: "merged-not-verified-live: futile-visit latch (townLatched) now holds in the field for Resource.TripWindowMin, lifted by a potion, KitPotionGold of new gold or life under PotionEmergencyPct; tripDueNow honors it. Proof: TestPovertyChurnFieldHold (offline Sorceress + Barbarian, FAIL without the fix, PASS with). goal.go patch for the main-loop trigger in report."
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "G1 Barbarian arm: town entries per GAME minute and wasted guard entries read with internal/churnmetric (docs/g1-churn-metric.md), no RED from churn; the 3 per wall-minute rule is retired; short proof first (scenario or differential)"
started: 2027-01-01
evidence: "go test -p 1 -run PovertyChurn ./internal/bot PASS; same test FAIL with the field hold removed"
owns:
  - "internal/bot/"
  - "internal/bot/goal.go"
exclusive: []
contracts: []
updated_date: '2027-01-01 17:51'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Findings: ~/.cache/lane-bot/g1-town-bounce-2027-01-01.md (5 arms, 6-7 town entries/min, median gap 4 s; gold 36 vs kit 190, no portal, no merc). Coordinator GO 2027-01-01. Merc-down leave TP (internal/combat/mercfield.go:76) is a separate hero card. Owner rule 2027-01-01: name the proof in result.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Proof before any long arm: a Proving Ground scenario or differential shows PASS/FAIL for the poverty churn (gold below kit cost, no portal scroll, no merc: no repeat leave-panic-return within N s)
- [x] #2 Breaker in internal/bot (not goal.go, hot file; patch to the integrator if needed) with a two-build test
- [ ] #3 Live check: G1 Barbarian arm: town entries per GAME minute and wasted guard entries read with internal/churnmetric (docs/g1-churn-metric.md), no RED from churn; the 3 per wall-minute rule is retired; short proof first (scenario or differential) (live check)
<!-- AC:END -->
