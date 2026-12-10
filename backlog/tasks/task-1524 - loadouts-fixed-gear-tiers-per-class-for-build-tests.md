---
id: TASK-1524
title: 'loadouts: fixed gear tiers per class for build tests'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-03T03:49:00Z'
updated_date: '2026-12-03T04:20:00Z'
labels:
  - docs
  - research
milestone: m-6
dependencies: []
priority: medium
ordinal: 695000
card: "loadouts"
branch: agent/loadouts
lane: next
owns:
  - "docs/research/"
exclusive: []
contracts: []
result: "Research doc docs/research/fixed-loadouts-2026-12-02.md: Normal gear tiers clvl 10/18/24/30 for Paladin and Sorceress (codes V from the 1.14d tables, rolls U) and the SETUP-EQUIPPED label with staged tier-up. Docs only; not verified live."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: gear must be a controlled variable in build tests (user 2026-12-02). Done when: the doc lists tiers and the Proving Ground application with an honest label.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Doc lists Normal tiers clvl 10/18/24/30 for Paladin and Sorceress with codes tagged V or U
- [x] #2 Doc states how a Proving Ground row applies a tier and the honest label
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
