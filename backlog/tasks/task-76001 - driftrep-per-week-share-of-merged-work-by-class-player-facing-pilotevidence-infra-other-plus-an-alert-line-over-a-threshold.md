---
id: TASK-76001
title: 'driftrep: per-week share of merged work by class (player-facing / pilot+evidence / infra / other) plus an alert line over a threshold'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-27T20:42:00Z'
labels:
  - ops
  - feature
  - lane-ops
dependencies: []
priority: medium
ordinal: 69447000
card: "driftrep"
no_milestone: "owner GO 2026-12-27 via coordinator after the ADR 0036 audit (51% of merged work is bot/lab evidence, 11% player-facing; of 200 open NOW/NEXT cards 147 serve the bot, 9 the player)"
branch: agent/driftrep
lane: next
verified: U
owns:
  - "tools/backlog/drift_report.py"
  - "tools/backlog/test_drift_report.py"
  - "tools/backlog/drift-thresholds.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
owner GO 2026-12-27 via coordinator after the ADR 0036 audit (51% of merged work is bot/lab evidence, 11% player-facing; of 200 open NOW/NEXT cards 147 serve the bot, 9 the player). Depends on serveskey only for the key name (script works without it). Doc+script only; not on the tag path.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 tools/backlog/drift_report.py (or plan.py --drift) prints per-week share of merged work by class using the card serves: key where present and the lane+keyword rule of the ADR 0036 audit otherwise (docs/adr/0036-idle-vs-play-balance.md and the audit doc it cites), plus the same split for open NOW/NEXT cards; an ALERT line when the pilot+evidence share of merges or of NOW/NEXT exceeds the threshold in tools/backlog/drift-thresholds.json (placeholder 50 percent, owner sets it); read-only; tests with a fixture; preflight clean
- [ ] #2 The wiring into the coordinator tick is stated exactly (file and line the coordinator or ops-repo owner must add, since the tick is not in this lane); the class rule is documented in the script header
<!-- AC:END -->
