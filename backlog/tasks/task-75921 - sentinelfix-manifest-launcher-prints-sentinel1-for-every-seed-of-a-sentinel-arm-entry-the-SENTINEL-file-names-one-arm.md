---
id: TASK-75921
title: >-
  sentinelfix: manifest launcher prints sentinel=1 for every seed of a sentinel
  arm entry, the SENTINEL file names one arm
status: Done
assignee:
  - credit-runner
created_date: '2026-12-26T18:40:00Z'
updated_date: '2026-12-26T19:22:00Z'
labels:
  - ops
  - bug
  - lane-lab
dependencies: []
priority: medium
ordinal: 69415000
card: "sentinelfix"
no_milestone: "lab live tests 2026-12-26"
branch: agent/sentinelfix
lane: next
verified: U
result: "plan rows mark only the first seed of the sentinel arm entry; offline tests only, not live"
evidence: "python3 -I tools/provingground/exp/exp_test.py: 11 OK"
owns:
  - "tools/provingground/exp/manifest.py"
  - "tools/provingground/exp/exp_test.py"
  - "tools/provingground/exp/launch.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
mn1-paldoor dry run printed sentinel=1 for all 3 seeds; fix in manifest.py plan rows
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Exactly one sentinel run per manifest (first seed of the sentinel arm entry); dry run, ARM.txt and SENTINEL agree
<!-- AC:END -->
