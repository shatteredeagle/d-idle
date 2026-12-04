---
id: TASK-1632
title: 'sweepnight: standing route sweeps over every Act 1 and 2 quest and area'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-04T18:21:00Z'
labels:
  - bot
  - probe
milestone: m-14
dependencies: []
priority: high
ordinal: 737000
card: "sweepnight"
branch: agent/sweepnight
lane: next
verify: live
verified: U
controls: TODO
owns:
  - "data/sweeps/coverage.json"
  - "data/sweeps/segments.json"
  - "data/sweeps/embed.go"
  - "data/sweeps/trend.jsonl"
  - "internal/sweep/data.go"
  - "internal/sweep/gen.go"
  - "internal/sweep/classify.go"
  - "internal/sweep/report.go"
  - "internal/sweep/sweep_test.go"
  - "internal/sweep/classify_test.go"
  - "cmd/d2scenario/sweep.go"
  - "cmd/d2scenario/sweep_test.go"
  - "cmd/d2scenario/main.go"
  - "internal/splits/splits.json"
  - "data/seeds/heldout.json"
  - "docs/research/route-coverage-2026-12-04.md"
  - "docs/probes/route-sweep-first-2026-12-04.md"
  - "docs/process/route-sweeps.md"
  - "tools/sweeps/nightly.sh"
  - "tools/sweeps/com.didle.sweepnight.plist"
  - "tools/sweeps/README.md"
exclusive:
  - "d2d-lab-binary"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision 2026-12-04: standing route sweeps (nightly, many seeds, trend) to prove out every Act 1 and Act 2 quest and area before the long soaks. Fix nothing except one-line harness bugs; the catalogue becomes cards.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 coverage matrix data/sweeps/coverage.json (Act 1 and 2 Normal quests, areas, waypoints, evidence V/S/U) checked by a test against questboard/campaign/plan data, rendered to docs/research/route-coverage-2026-12-04.md
- [ ] #2 segment definitions data/sweeps/segments.json (start state, goal, virtual-minute budget, failure classes; unsupported segments with reason) for Act 1 end to end and Act 2
- [ ] #3 d2scenario sweep runner: check, gen, run (resume, N seeds), classify, trend, report; unit tests green
- [ ] #4 first Act 1 sweep (seeds 700-799 range registered as sweeps in data/seeds/heldout.json before the run) and first Act 2 segments run, failure catalogue in docs/probes/route-sweep-first-2026-12-04.md
- [ ] #5 nightly command, launchd plist proposal and alarm line documented (docs/process/route-sweeps.md, tools/sweeps/)
<!-- AC:END -->
