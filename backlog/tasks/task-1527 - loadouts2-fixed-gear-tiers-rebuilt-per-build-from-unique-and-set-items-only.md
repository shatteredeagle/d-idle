---
id: TASK-1527
title: 'loadouts2: fixed gear tiers rebuilt per build from unique and set items only'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-03T04:09:00Z'
updated_date: '2026-12-03T04:27:00Z'
labels:
  - docs
  - research
milestone: m-6
dependencies: []
priority: medium
ordinal: 696000
card: "loadouts2"
branch: agent/loadouts2
lane: next
result: "docs/research/fixed-loadouts-2026-12-02.md rev 2: per-build needs, unique and set items only, T10-T30 tables for Paladin v2 and Sorceress normal30, item facts read from the 1.14d tables (V), obtainability by ilvl (EXP), fork equip gaps (named unique/set give, equip of non-normal items). Docs only, not verified live."
owns:
  - "docs/research/"
exclusive: []
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 doc lists T10/T18/T24/T30 per class from table-verified unique and set items only
- [x] #2 fork equip gaps listed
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
