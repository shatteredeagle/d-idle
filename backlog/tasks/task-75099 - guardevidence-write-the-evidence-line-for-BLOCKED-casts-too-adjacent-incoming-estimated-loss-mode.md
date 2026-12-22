---
id: TASK-75099
title: >-
  guardevidence: write the evidence line for BLOCKED casts too (adjacent,
  incoming, estimated loss, mode)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T22:43:00Z'
updated_date: '2026-12-19T03:08:00Z'
labels:
  - bot
  - chore
  - lane-bot
  - merged-not-verified
milestone: m-21
dependencies: []
priority: medium
ordinal: 69031000
card: "guardevidence"
branch: agent/guardevidence
lane: next
verified: live
owns:
  - "internal/combat/evidence.go"
  - "internal/combat/guardevidence_test.go"
  - "internal/resource/castguard.go"
exclusive: []
contracts: []
result: "Closed 2026-12-20 (cleanup TASK-75229): blocked-cast evidence present: rule=portalGuard outcome=blocked in the guard-mode and leaveTime arms (e.g. LA6191 464 blocked vs 219 allowed, RG6186 601 vs 216; scanned 24 earned arm logs). Original result: merged, not verified live. Blocked casts write combat evidence rule=portalGuard outcome=blocked (adjacent, reached, incoming, loss, limit, exposureMs, dmgKnown, life, mode), once per 8 s; no decision change. Live check: grep outcome=blocked in the next guard-mode arm logs."
evidence: "go vet and go test -p 1 ./internal/combat ./internal/resource (TestPortalGuardBlockedEvidenceTwoBuilds, Sorceress and Paladin); cleanup 2026-12-20: grep outcome blocked in the bot.log.zst of LA6191, RG6186; merge 4aae08a760 (agent/guardevidence)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From lane-lab's guard-mode read (2026-12-18, arms GA/GB/GC on guardone tip c42b5231b): 'combat early portal skipped' lines carry only {gate, life, scrolls, action}; the 'combat evidence rule=portalGuard outcome=allowed' line carries adjacent, incoming, dmgKnown, life and mode but ONLY for allowed casts; a BLOCKED cast writes no evidence line, so the estimator's predicted loss cannot be compared with the observed loss per blocked skip. Add the same evidence line for outcome=blocked (adjacent, incoming, estimated loss, castMs/exposure, dmgKnown, life, mode), rate-limited like the skip line (once per reason per 8 s); no decision change; test for Sorceress and Paladin. Depends on guardone (TASK-75087): start after it is on main (same files).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 blocked casts write an evidence line with the guard's inputs, rate-limited, test for two builds
<!-- AC:END -->
