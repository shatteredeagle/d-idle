---
id: TASK-75099
title: >-
  guardevidence: write the evidence line for BLOCKED casts too (adjacent,
  incoming, estimated loss, mode)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-18T22:43:00Z'
updated_date: '2026-12-19T03:08:00Z'
labels:
  - bot
  - chore
  - lane-bot
milestone: m-21
dependencies: []
priority: medium
ordinal: 69031000
card: "guardevidence"
branch: agent/guardevidence
lane: next
verified: U
owns:
  - "internal/combat/evidence.go"
  - "internal/combat/guardevidence_test.go"
  - "internal/resource/castguard.go"
exclusive: []
contracts: []
result: "merged, not verified live. Blocked casts write combat evidence rule=portalGuard outcome=blocked (adjacent, reached, incoming, loss, limit, exposureMs, dmgKnown, life, mode), once per 8 s; no decision change. Live check: grep outcome=blocked in the next guard-mode arm logs."
evidence: "go vet and go test -p 1 ./internal/combat ./internal/resource (TestPortalGuardBlockedEvidenceTwoBuilds, Sorceress and Paladin)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From lane-lab's guard-mode read (2026-12-18, arms GA/GB/GC on guardone tip c42b5231b): 'combat early portal skipped' lines carry only {gate, life, scrolls, action}; the 'combat evidence rule=portalGuard outcome=allowed' line carries adjacent, incoming, dmgKnown, life and mode but ONLY for allowed casts; a BLOCKED cast writes no evidence line, so the estimator's predicted loss cannot be compared with the observed loss per blocked skip. Add the same evidence line for outcome=blocked (adjacent, incoming, estimated loss, castMs/exposure, dmgKnown, life, mode), rate-limited like the skip line (once per reason per 8 s); no decision change; test for Sorceress and Paladin. Depends on guardone (TASK-75087): start after it is on main (same files).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 blocked casts write an evidence line with the guard's inputs, rate-limited, test for two builds
<!-- AC:END -->
