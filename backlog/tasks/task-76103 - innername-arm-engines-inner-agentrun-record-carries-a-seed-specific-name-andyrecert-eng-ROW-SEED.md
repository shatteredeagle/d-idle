---
id: TASK-76103
title: 'innername: arm engine''s inner agentrun record carries a seed-specific name (andyrecert-eng-ROW-SEED)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-28T20:28:00Z'
labels:
  - ops
  - chore
  - lane-lab
milestone: m-23
dependencies: []
priority: medium
ordinal: 69490000
card: "innername"
serves: "evidence"
branch: agent/innername
lane: next
verified: U
owns:
  - "tools/provingground/andyrecert.sh"
  - "tools/provingground/andyrecert_drain_test.sh"
result: "engine D2D_AGENT is now andyrecert-eng-ROW-SEED (was plain andyrecert); not verified live, offline drain test only"
evidence: "tools/provingground/andyrecert_drain_test.sh all ok; new case FAILs on the old line (agent name andyrecert), passes after"
exclusive: []
contracts: []
updated_date: '2026-12-28 21:31'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Orrery arms trial blocker (PR #200 review): a job-scope SIGKILL leaves the engine (group B in the d2-arms scope) running and its record plain 'andyrecert', which a name-based reap cannot target safely. Do not reuse the outer name andyrecert-<row>-<seed>: slotkeeper2 counts every andyrecert-level.* alive record (would double count) and g1-stoploss reaps by the exact outer name. Code half: coordinator briefs a worker; lane-lab files, runs and verifies.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 andyrecert.sh exports D2D_AGENT=andyrecert-eng-<row>-<seed> (not plain andyrecert) so the second agentrun that d2dslot.sh starts for the engine is registered per seed; slotkeeper2's 'andyrecert-level.* alive' count and g1-stoploss exact-name reaping are unchanged (the new prefix does not match them); drain test covers the name
<!-- AC:END -->
