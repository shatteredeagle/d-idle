---
id: TASK-76084
title: 'amalever2: Amazon stall-exit lever night 2 probe doc (amajab vs ammoFirst control)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-28T18:39:00Z'
labels:
  - docs
  - probe
  - lane-lab
milestone: m-14
dependencies: []
priority: medium
ordinal: 69485000
card: "amalever2"
serves: "evidence"
branch: agent/amalever2
lane: next
verified: U
controls: 'free: read-only analysis'
result: "not verified live: amajab 2 of 4 green vs control 1 of 4 (amahold 1 of 4), fails the 3-of-4 bar; the two failing arms deadlock at 0 arrows and under 81 gold and the jab fallback never engaged; town.ammoFallback should not merge"
evidence: "python3 -I lever_stats.py over exp-lever-amazon-{amajab-r,ammoctl,amahold}-2026-12-28 bot logs; zstdcat greps of arms 129444 and 129447; docs/probes/amazon-lever-night2-2026-12-28.md"
owns:
  - "docs/probes/amazon-lever-night2-2026-12-28.md"
exclusive: []
contracts: []
updated_date: '2026-12-28 18:47'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/probes/amazon-lever-night2-2026-12-28.md with per-seed table for amajab-r and the night-1 control (clvl/kills/deaths at vmin 250/500/1000, minutes at 0 arrows, longest stretch, kills/h)
- [x] #2 Verdict: amajab 2 of 4 green vs control 1 of 4, fails the 3-of-4 bar; town.ammoFallback should not merge; stall needs an exit that works when the hero starts broke; next test named
<!-- AC:END -->
