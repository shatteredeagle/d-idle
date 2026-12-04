---
id: TASK-1586
title: 'knobrule: drop knob_net owner-ok, knob budget is a report'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-04T00:45:00Z'
updated_date: '2026-12-04T01:38:00Z'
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
result: "knob_net owner-ok dropped (owner 2026-12-03): the knob budget is a report only (REPORT: +N net knobs, informational); docs, decisions.md line and knobbudget.py updated. Verified offline: python3 -I tools/ci/test_knobbudget.py (10 OK), python3 tools/ci/ownscheck.py, python3 -I tools/backlog/check.py, python3 -I tools/contracts/check.py, go run ./cmd/leakcheck -mode fail (0 hits). Not live-verified (no game needed)."
evidence: "test_knobbudget.test_net_rise_is_report_only; ownscheck ok (agent/knobrule); leakcheck 0 hits"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 rule and enforcement text updated
- [x] #2 knobbudget reports net knobs as informational
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
