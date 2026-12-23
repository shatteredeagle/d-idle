---
id: TASK-75543
title: 'amazonrowline: Amazon scoped Andariel row back to the evidence line (45/60)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-23T12:59:00Z'
updated_date: '2026-12-23T13:51:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 69296000
card: "amazonrowline"
no_milestone: "follow-up cards of the amazonboss2 study (TASK-75542)"
branch: agent/amazonrowline
lane: next
verify: live
verified: U
result: "merged, not verified live: Amazon-scoped Andariel row back to retreatPct 45 / noPotionRetreatPct 60 (the unscoped values; the 60/70 raise of amazonandyrow was a mistake, 44 of 55 retreats would not have fired under 45/60); data only; effcfg config_hash unchanged (91c76e41246d), no gates.json bump"
evidence: "go vet ./internal/boss; go test -p 1 ./internal/boss (amazonandyrow_test.go checks Amazon 45/60, unscoped 45/60, Sorceress 40/60, Paladin 45); nice -n 19 go run ./cmd/effcfg --app hash 91c76e41246d before and after"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "an earned Amazon Andariel arm shows retreats later than 51-67 percent life and no more deaths per run than seed 6212"
started: 2026-12-23
owns:
  - "internal/boss/encounters.json"
  - "internal/boss/amazonandyrow_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: docs/probes/amazonboss2-cause-2026-12-23.md section 2 (the 60/70 raise of amazonandyrow made retreats fire about a hit earlier, 44 of 55 would not have fired under 45/60). Coordinator 2026-12-23: the raise was a mistake. Revert or set the Amazon-scoped Andariel row to what the evidence supports, data only. Report the config_hash effect; if encounters.json moves it, the card goes alone. Done when: row changed, boss tests pass on Sorceress and Amazon rows, hash effect stated; live check open (earned rerun of seed 6212).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Amazon scoped Andariel row retreatPct/noPotionRetreatPct set to the evidence value with evidence_ref; tests on two classes
- [x] #2 config_hash effect stated (effcfg before/after)
- [ ] #3 Live check: an earned Amazon Andariel arm shows retreats later than 51-67 percent life and no more deaths per run than seed 6212 (live check)
<!-- AC:END -->
