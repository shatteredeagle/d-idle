---
id: TASK-76409
title: 'necrodead: delete the dead p = snap.Player after the walk re-read in KeepSummons (staticcheck SA4006)'
status: Verify
assignee:
  - credit-runner
created_date: '2027-01-02T06:30:00Z'
labels:
  - bot
  - chore
  - lane-hero
dependencies: []
priority: low
ordinal: 69609000
card: "necrodead"
serves: "evidence"
no_milestone: "ops staticcheck finding relayed by the coordinator"
branch: agent/necrodead
lane: next
epic: epic-decisiontree
verified: U
owns:
  - "internal/combat/necro.go"
exclusive: []
contracts: []
result: "Deleted the one dead line `p = snap.Player` after the walk re-read in KeepSummons (internal/combat/necro.go): p is redeclared at the top of every loop iteration and castSummon takes snap, so nothing read it. No behaviour change. go vet ./internal/combat clean, go test -p 1 -count=1 ./internal/combat ok, decisionbudget --strict ok K 551 D 2231 L 562 (equal to main). Not verified live (no behaviour to verify)."
evidence: "read of origin/main necro.go KeepSummons; go vet + go test ./internal/combat; python3 -I tools/ci/decisionbudget.py --strict"
updated_date: '2027-01-02 08:40'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Ops staticcheck experiment (relayed by the coordinator): internal/combat/necro.go KeepSummons assigns p = snap.Player after the walk re-read and never uses it (p is redeclared at the top of each loop iteration; castSummon takes snap). Verified by reading before deleting.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the dead assignment is removed; go vet and go test internal/combat unchanged; strict ratchet equal
<!-- AC:END -->
