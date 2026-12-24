---
id: TASK-75725
title: 'reverifypr3: independent re-verifier for ladder PR 3 (d2d.statehash/1)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-24T07:08:00Z'
updated_date: '2026-12-24T07:23:00Z'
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
result: 'verdict INCOMPLETE for ladder PR 3 at fork ea0a243dc: engine lines behaviour-neutral at defaults (ladder exception condition holds); tests pass (600 cases, 5 processes ok), pr_guard 0/0; open: six structs swept, unhashed members not on the list (H1 residue), body lacks siblings and World::cues reasons, full ctest not run (strict-build red on host GCC 16 outside the diff). Docs only, not live.'
evidence: 'worker host, build-l3 at fork ea0a243dc, nice 19 via tools/agentrun.sh reverifypr3: ./test_state_hash (600 cases, 0 failures), ./test_state_hash_procs (5 processes ok), ./test_world_determinism (ok, 750 ticks), tools/pr_guard.py 4c5eb09ce HEAD (0 FAIL, 0 WARN); doc docs/upstream/reverifier-pr3-statehash-2026-12-24.md'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Opus re-verifier pass on fork branch ladder3-statehash ea0a243dc against the pack at agent/pr3fix2 198181698b. Done when the doc is merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Behaviour-neutral recheck of the engine lines at defaults, verdict with lines
- [x] #2 First verifier findings re-checked; Fight, Spawning, Monster, Missile, UnitState, Item swept against the hash
- [x] #3 Presubmit FAIL and WARNs triaged; light tests re-run
<!-- AC:END -->
