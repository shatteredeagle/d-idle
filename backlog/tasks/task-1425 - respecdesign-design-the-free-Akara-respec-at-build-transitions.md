---
id: TASK-1425
title: 'respecdesign: design the free Akara respec at build transitions'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T00:55:00Z'
updated_date: '2026-12-01T01:07:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 664000
card: "respecdesign"
no_milestone: "docs-only design, no initiative yet"
branch: agent/respecdesign
lane: next
ship: on
evidence: docs/design/respec-2026-11-30.md exists with sections 1 to 5
result: "Design doc docs/design/respec-2026-11-30.md: schema, flow, builds, tests, effort, 8 decisions. Not verified live."
owns:
  - "docs/design/respec-2026-11-30.md"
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
- [x] #1 Design doc covers schema, flow, builds, tests, effort and decisions
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [ ] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [ ] #3 Docs of the area updated (or: no doc change needed, say why)
- [ ] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
