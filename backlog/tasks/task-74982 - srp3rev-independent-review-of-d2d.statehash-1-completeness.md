---
id: TASK-74982
title: 'srp3rev: independent review of d2d.statehash/1 completeness'
status: Done
assignee:
  - live-agent
created_date: '2026-12-17T20:34:00Z'
updated_date: '2026-12-17T20:54:00Z'
labels:
  - docs
  - research
  - lane-lab
dependencies: []
priority: high
ordinal: 68982000
card: "srp3rev"
no_milestone: "owner order 2026-12-17 scenario runner"
branch: agent/sr-p3-review
lane: now
epic: epic-scenariorunner
verified: "offline"
owns:
  - "docs/probes/sr-p3-hash-review.md"
exclusive: []
contracts: []
result: "review done, not verified live (reading only): GO WITH FIXES; d2d.statehash/1 misses the Spawning RNGs and state, object seeds in GameData, found_uniques, ~120 Monster and ~90 Hero members, quest records; GroundItem timed/asleep are commented out; docs/probes/sr-p3-hash-review.md | Closed Done offline 2026-12-20 (bclean-verify8): docs/research/finding card: its output is the named doc or probe, nothing runs live (verify-matrix 2026-12-17 class X/D)"
evidence: "read the fork scratch clone at db7b4c8119a10b0cdbee47093c8b3da2b5cd5d95 (statehash.cpp, world.hpp, fight.hpp, ai/units.hpp, loot.hpp, spawning.hpp, level.hpp, npc.hpp, d2s headers) with a member-vs-hash script; no build, no run | closing basis: docs/research/finding card: its output is the named doc or probe, nothing runs live; tests/commits as listed above, not re-run in the cleanup"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Review of P3.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the review lists every World member as hashed, excluded or missing with severity and the fixes to make
<!-- AC:END -->
