---
id: TASK-76397
title: 'tripheal: goal.go in-town ''town trip'' line uses tripHealKV (log text only, integrator patch of dtlog-trip)'
status: Verify
assignee:
  - credit-runner
created_date: '2027-01-02T02:40:00Z'
labels:
  - bot
  - chore
  - lane-bot
dependencies: []
priority: low
ordinal: 69606000
card: "tripheal"
serves: "infra"
no_milestone: "dtlog-trip TASK-76339 integrator patch, coordinator ask 2027-01-03"
branch: agent/dtlog-tripheal
lane: next
verified: U
result: "goal.go:188 in-town 'town trip' line now uses tripHealKV (old attributes plus input and tune); log text only, knobs 0 paths 0; go vet + go test -p 1 ./internal/bot pass. Merged, not verified live."
evidence: "go vet ./internal/bot; go test -p 1 ./internal/bot; tools/preflight-local.sh"
owns:
  - "internal/bot/goal.go"
exclusive: []
contracts: []
updated_date: '2027-01-02 03:16'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Replaces the inline kv list of the in-town 'town trip' line (goal.go:188) with r.tripHealKV(snap, l.trip.plan.Reason)...: same old attributes plus input and tune. Log text only, no behaviour change, no knob. goal.go integrator patch for hero's dtlog-trip (TASK-76339, main 87077a52f7). Counts: knobs 0, paths 0.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 goal.go:188 uses tripHealKV; go vet and go test -p 1 ./internal/bot pass; no behaviour change
<!-- AC:END -->
