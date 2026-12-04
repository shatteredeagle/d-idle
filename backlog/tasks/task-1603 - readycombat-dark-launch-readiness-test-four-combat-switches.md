---
id: TASK-1603
title: 'readycombat: dark-launch readiness test, four combat switches'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-04T02:43:00Z'
labels:
  - ops
  - probe
milestone: m-13
dependencies: []
priority: medium
ordinal: 730000
card: "readycombat"
branch: agent/readycombat
lane: next
verified: U
owns:
  - "docs/probes/darklaunch-ready-combat-2026-12-03.md"
  - "tools/provingground/scenarios/readycombat.json"
  - "tools/provingground/readycombat_stats.py"
  - "tools/provingground/readycombat.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Owner approved the test 2026-12-03. Test and report only; no default is changed. Done when the report lists a verdict per switch.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Four switches tested with their enable criteria in the lab, on vs off, seeds 300-305
- [ ] #2 Report docs/probes/darklaunch-ready-combat-2026-12-03.md with PASS/FAIL/NOT TESTABLE, numbers, commands, recommendation per switch
- [ ] #3 Checks clean: ownscheck, backlog, contracts, leakcheck
<!-- AC:END -->
