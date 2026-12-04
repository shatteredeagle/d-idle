---
id: TASK-1703
title: 'engagetune: Sorceress commit rows must not slow kills'
status: In Progress
assignee:
  - live-agent
created_date: '2026-12-04T23:00:00Z'
labels:
  - bot
  - probe
dependencies: []
priority: high
ordinal: 739000
card: "engagetune"
milestone: m-17
branch: agent/engagetune
lane: now
evidence: docs/probes/engagement-tune-2026-12-04.md
verified: live on the Mac lab (direction only, CHEATED/IMPOSSIBLE setup rows)
result: "TO FILL"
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
- [ ] #1 Sorceress time to 10th kill within noise of the before arm, hostiles left and switches kept (seeds 800-807, Mac lab)
- [x] #2 Requeues are not counted as drops in engagement_stats.py; ttc10 is no longer negative
- [ ] #3 Paladin rows unchanged, reported again with the tuned arm
<!-- AC:END -->
