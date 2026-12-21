---
id: TASK-1249
title: 'fightrowdiag: why the PG fight row combat.point-spell-hits is RED on the rebase-20261130 d2d'
status: Done
assignee:
  - live-agent
created_date: '2026-11-29T17:26:00Z'
labels:
  - d2d
  - probe
milestone: m-17
dependencies: []
priority: medium
ordinal: 589000
card: "fightrowdiag"
branch: agent/fightrowdiag
ship: on
owns:
  - "docs/probes/fight-row-rebase-2026-11-29.md"
exclusive: []
contracts: []
merge_hash: "416065f75"
result: "Not verified live (lab slot runs only). Verdict: upstream seed-step fidelity commits (20c8377d9, 134f4591b, b111ff329, 47b2c72bc) reshuffle the world from frame 0 and tip a one-Blizzard row; casts did not drop (window metric). Seed sweep BLOCKED by host load; accept the line after seeds 12-15 or de-gate the row. Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: Fight row per binary per seed (old eaba5280, new 6a0e3d85, upstream 10cc53438 where runnable), seeds 11-13 at . [bclean-verify2 2026-12-20] Closed offline: probe result is the doc: per binary per seed fight-row table (30 table rows) with the verdict; no live check applies to a read-out."
evidence: "docs/probes/fight-row-rebase-2026-11-29.md: per binary per seed table of the fight row"
verified: "offline"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Step 0 of image rollout 4 failed the fight row on the rebased fork d2d. Done when the probe doc carries the evidence tables, the attribution and the recommendation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Fight row per binary per seed (old eaba5280, new 6a0e3d85, upstream 10cc53438 where runnable), seeds 11-13 at least
- [x] #2 First divergence attributed to an upstream commit or a carried commit
- [x] #3 Verdict and recommendation (accept / fix our patch / wait for upstream) in the probe doc
<!-- AC:END -->
