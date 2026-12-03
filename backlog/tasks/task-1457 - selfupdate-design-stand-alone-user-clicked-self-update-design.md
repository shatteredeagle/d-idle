---
id: TASK-1457
title: 'selfupdate-design: stand-alone user-clicked self-update design'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T11:28:00Z'
updated_date: '2026-12-01T11:38:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 680000
card: "selfupdatedesign"
no_milestone: "docs-only design for the standalone line"
branch: agent/selfupdate-design
lane: next
owns:
  - "docs/design/standalone-selfupdate-2026-12-01.md"
exclusive: []
contracts: []
result: "Design doc docs/design/standalone-selfupdate-2026-12-01.md: signed manifest, staged swap at next start, rollback, 8 slices. Docs only, not verified live."
evidence: "docs/design/standalone-selfupdate-2026-12-01.md"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Design for the user-clicked self-update of the stand-alone bundle. Done when the doc is committed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Design doc covers manifest, verification, swaps, rollback, failure modes, UI hook, tests, CI, slices
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: docs only, no Go tests; checks below
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why): the design is the doc
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: not verified live (docs only)
<!-- DOD:END -->
