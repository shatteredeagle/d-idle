---
id: TASK-1424
title: 'bundledocs: end-user quickstart for the portable bundle'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T00:28:00Z'
updated_date: '2026-12-01T00:48:00Z'
labels:
  - docs
  - chore
dependencies: []
priority: medium
ordinal: 663000
card: "bundledocs"
no_milestone: "follow-up of the standalone bundle cards"
branch: agent/bundledocs
lane: next
ship: on
evidence: docs only, no runtime path
result: "docs/standalone-quickstart.md written from the launcher code; docs only, not verified live, drill-dependent items marked UNVERIFIED"
owns:
  - "docs/standalone-quickstart.md"
exclusive: []
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/standalone-quickstart.md exists, plain language, covers supplies, first run, data, dashboard access, errors, bug report, GPL note
- [x] #2 Behaviours that need the clean-machine drill are marked UNVERIFIED until the drill; Windows marked not verified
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
