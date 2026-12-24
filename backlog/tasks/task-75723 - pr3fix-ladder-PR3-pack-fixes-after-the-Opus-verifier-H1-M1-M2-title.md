---
id: TASK-75723
title: 'pr3fix: ladder PR3 pack fixes after the Opus verifier (H1, M1, M2, title)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-24T05:26:00Z'
updated_date: '2026-12-24T05:34:00Z'
labels:
  - d2d
  - upstream-pr
  - lane-decomp
milestone: m-18
dependencies: []
priority: medium
ordinal: 69350000
card: "pr3fix"
branch: agent/pr3fix
lane: next
verified: U
owns:
  - "docs/research/pr-ladder3-statehash-evidence-pack.md"
exclusive: []
contracts: []
result: "Fork ladder3-statehash amended to 6ab378c91 on the private remote; test_state_hash 600 cases, 0 failures, procs and world_determinism ok; pack updated (sweep, counts, tags, Option B title, both game.exe readings). Not verified live; unposted; full ctest and verifier GO open."
evidence: "test_state_hash, test_state_hash_procs, test_world_determinism in build-l3; pr_guard 0 FAIL 0 WARN; git ls-remote of the private remote for ladder3-statehash = 6ab378c91fdece9b9509b1fc2aa5bf82c9124ac1"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Fork branch ladder3-statehash amended (6ab378c91) and pushed to the private remote only
- [x] #2 Pack updated: H1 sweep and not-covered list, M1 counts, M2 tags, Option B title, both game.exe gate readings
<!-- AC:END -->
