---
id: TASK-75935
title: 'stopwire: launcher writes SIGNALS.min600.json before stopread enforce'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-26T22:52:00Z'
updated_date: '2026-12-26T23:28:00Z'
labels:
  - ops
  - bug
  - lane-lab
milestone: m-23
dependencies: []
priority: high
ordinal: 69418000
card: "stopwire"
branch: agent/stopwire
lane: next
verified: U
owns:
  - "tools/provingground/exp/launch.sh"
  - "tools/provingground/exp/exp_test.py"
exclusive: []
contracts: []
result: "launch.sh write_signals(): per poll, for each live arm whose newest pace line (tail read) is >= 600 game min and with no SIGNALS.min600.json, runs rowmetrics.py --panel --write-signals (EXP_ROWMETRICS_CMD override, max 3 tries, marker .signals-try-N), then stopread enforce. Widened files: none. Not verified live."
evidence: "python3 -I tools/provingground/exp/exp_test.py (18 ok), stopread_test.sh ok, bash -n launch.sh"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 launch.sh writes SIGNALS.min600.json once game minute 600 is passed
- [x] #2 tests: at 600 invoked, below not, present not
<!-- AC:END -->
