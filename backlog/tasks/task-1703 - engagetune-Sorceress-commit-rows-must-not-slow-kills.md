---
id: TASK-1703
title: 'engagetune: Sorceress commit rows must not slow kills'
status: Done
assignee:
  - live-agent
created_date: '2026-12-04T23:00:00Z'
updated_date: '2026-12-07T21:39:00Z'
labels:
  - bot
  - probe
milestone: m-17
dependencies: []
priority: high
ordinal: 739000
card: "engagetune"
branch: agent/engagetune
lane: now
evidence: docs/probes/engagement-tune-2026-12-04.md
verified: live on the Mac lab (direction only, CHEATED/IMPOSSIBLE setup rows)
result: "Sorceress commit rows tuned with one data field, killFirstReach 20 (kill-first bonus only within spell reach; four Sorceress builds). Mac lab, seeds 800-807, direction only, CHEATED/IMPOSSIBLE setup, all GREEN, 0 deaths, writes after start 0: time to 10th kill 70.75 s (after) to 56.55 s (before arm 55.3 s), hostiles left 3.9 percent (after 4.25), switches 7.5 (after 8.5), dropped 0 (requeues no longer counted as drops). Holdout seeds 808-815: ttc10 58.85 vs before 67.7 and after 71.4, but hostiles left 10.15 percent vs after 8.55 (misses by about one fight), switches 7.0 vs 6.5. Per seed the ttc10 is below before on 4 of 8 in both sets and kills/min is 7.5 vs 8.5 on 800-807 (equal on the holdout): not clean. stickBonus changes nothing; minCommitMs 300 and no-requeue are worse for left. Paladin rows unchanged (tuned = after, identical kills and switches). engagement_stats.py fixed (ttc10 from the first tick, requeued column). Verified live on the Mac lab; offline tests in internal/combat."
controls: "see docs/probes/engagement-tune-2026-12-04.md section 2 (variable-control.md: direction only, same seeds 800-807 plus holdout 808-815, same engine, one factor per arm, decision rule written before the tuned run)"
owns:
  - "internal/combat/classdata/profiles.json"
  - "internal/combat/commit_test.go"
  - "tools/provingground/engagement_stats.py"
  - "docs/probes/engagement-tune-2026-12-04.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision 2026-12-04: ship the engagefix `commit` block as is and tune the Sorceress rows so they do not slow kills (time to the 10th kill no worse than before, hostiles-left and target switches kept). One parameter at a time on the Mac lab, seeds 800-807. Also fix engagement_stats.py (ttc10 negative, requeues counted as drops).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Sorceress time to 10th kill within noise of the before arm, hostiles left and switches kept (seeds 800-807, Mac lab)
- [x] #2 Requeues are not counted as drops in engagement_stats.py; ttc10 is no longer negative
- [x] #3 Paladin rows unchanged, reported again with the tuned arm
<!-- AC:END -->
