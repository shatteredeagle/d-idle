---
id: TASK-1317
title: 'wireframekey: wireframe key and UI card warn'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T19:27:00Z'
updated_date: '2026-11-29T20:09:00Z'
labels:
  - ops
  - feature
milestone: m-10
dependencies: []
priority: medium
ordinal: 595000
card: "wireframekey"
branch: agent/wireframekey
result: "new_task --wireframe, check.py accepts https URL or n/a, cardstate WARNs for UI cards without it, howto Wireframes section; unit tests pass; offline tooling, not verified live"
lane: next
ship: on
evidence: tools/backlog tests and check.py pass; cardstate WARNs on a UI card without wireframe
owns:
  - "tools/backlog/"
  - "docs/backlog-howto.md"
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
- [x] #1 new_task --wireframe, check.py accepts the key, cardstate warns, howto section, tests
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
