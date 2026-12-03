---
id: TASK-1493
title: 'sorcseed13: Sorceress energy variant second seed (13)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-02T05:51:00Z'
updated_date: '2026-12-02T10:26:00Z'
labels:
  - docs
  - research
milestone: m-26
dependencies: []
priority: medium
ordinal: 695000
card: "sorcseed13"
branch: agent/sorcseed13
lane: next
owns:
  - "docs/probes/"
exclusive: []
result: "Seed 13, energy then baseline, both judged (1800 virtual min, writes after start 0, run live in the lab d2d). Energy gain repeated: clvl 16 at 422 vs 565, 17 at 623 vs 783, final clvl 20 vs 19; stall not seen on seed 13 for either. Verified live."
evidence: "docs/probes/sorceress-seed13-2026-12-02.md; scenarios loadout.sorceress-energy-fresh and loadout.sorceress-example-fresh seed 13"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Energy variant and baseline run on seed 13, one at a time, writes after start 0
- [x] #2 docs/probes/sorceress-seed13-2026-12-02.md with V-tagged verdicts and comparison to seed 12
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
