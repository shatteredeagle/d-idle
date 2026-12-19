---
id: TASK-75105
title: 'drainflake: the dry-mode slot claim is released right after printing, so late slots re-claim the same seed'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-19T03:44:00Z'
labels:
  - bot
  - bug
  - lane-ops
milestone: m-23
dependencies: []
priority: medium
ordinal: 69034000
card: "drainflake"
branch: agent/drainflake
lane: next
verified: U
owns:
  - "tools/provingground/andyrecert.sh"
  - "tools/provingground/andyrecert_drain_test.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From lane-ops (cause read in the code, not reproduced by forcing it; card text in the coordinator cache): andyrecert_drain_test.sh 'map' and 'precedence' fail intermittently while a live drain runs on the host and pass standalone. In dry mode slot() in andyrecert.sh releases its claim right after printing; under load a late slot re-claims the same seed, so the 6112/precedence checks in ts() see fewer than three distinct seeds. Fix: hold dry claims until 'wait'; make the test hermetic (private ANDY_OUT and registry dir) so a live drain cannot interfere. Result: merged, not verified live.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 dry claims held until wait, test hermetic, passes while a live drain runs
<!-- AC:END -->
