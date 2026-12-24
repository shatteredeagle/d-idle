---
id: TASK-75725
title: 'reverifypr3: independent re-verifier for ladder PR 3 (d2d.statehash/1)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-24T07:08:00Z'
labels:
  - docs
  - readonly
  - lane-decomp
dependencies: []
priority: medium
ordinal: 69352000
card: "reverifypr3"
no_milestone: "decomp lane, outside the coordinator queue"
branch: agent/reverifypr3
lane: next
verified: U
owns:
  - "docs/upstream/reverifier-pr3-statehash-2026-12-24.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Opus re-verifier pass on fork branch ladder3-statehash ea0a243dc against the pack at agent/pr3fix2 198181698b. Done when the doc is merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Behaviour-neutral recheck of the engine lines at defaults, verdict with lines
- [ ] #2 First verifier findings re-checked; Fight, Spawning, Monster, Missile, UnitState, Item swept against the hash
- [ ] #3 Presubmit FAIL and WARNs triaged; light tests re-run
<!-- AC:END -->
