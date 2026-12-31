---
id: TASK-76072
title: 'amalever1: Amazon stall-exit lever night 1 probe doc (amahold vs ammoFirst control)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-28T16:26:00Z'
labels:
  - docs
  - probe
  - lane-lab
milestone: m-14
dependencies: []
priority: medium
ordinal: 69475000
card: "amalever1"
serves: "evidence"
branch: agent/amalever1
lane: next
verified: U
controls: "free: read-only analysis of already finished lever arms; no new run, nothing measured here"
owns:
  - "docs/probes/amazon-lever-night1-2026-12-28.md"
exclusive: []
contracts: []
result: "doc written from re-run stats; amahold 1/4 vs control 1/4, no measurable gain; writes after start not obtained; not verified live (Unverified lever arms, docs only)"
evidence: "python3 -I lever_stats.py over the 8 bot.log.zst files; tools/preflight-local.sh"
updated_date: '2026-12-28 16:32'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/probes/amazon-lever-night1-2026-12-28.md with per-seed table for both arms (clvl/kills/deaths at vmin 250/500/1000, minutes at 0 arrows, longest 0-arrow gold<81 stretch, kills/h, writes after start)
- [x] #2 Verdict against the pass rule (stretch<=60, kills/h>300, >=3 of 4 green): amahold 1/4 vs control 1/4, no measurable gain
<!-- AC:END -->
