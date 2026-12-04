---
id: TASK-1586
title: 'knobrule: drop knob_net owner-ok, knob budget is a report'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-04T00:45:00Z'
labels:
  - ops
  - chore
dependencies: []
priority: medium
ordinal: 727000
card: "knobrule"
no_milestone: "one-off owner decision"
branch: agent/knobrule
lane: next
owns:
  - "docs/process/threshold-governance.md"
  - "docs/backlog-howto.md"
  - "docs/process/fast-lane.md"
  - "tools/ci/knobbudget.py"
  - "tools/ci/test_knobbudget.py"
  - "docs/decisions.md"
exclusive: []
allow-adr: true
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 rule and enforcement text updated
- [ ] #2 knobbudget reports net knobs as informational
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Tests run and named in result: (the exact commands)
- [ ] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [ ] #3 Docs of the area updated (or: no doc change needed, say why)
- [ ] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
