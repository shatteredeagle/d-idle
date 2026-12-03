---
id: TASK-1432
title: 'respecgate2: gold respec has no unlock gate (section 8 update)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T03:14:00Z'
updated_date: '2026-12-01T03:22:00Z'
labels:
  - docs
  - research
milestone: m-24
dependencies: []
priority: medium
ordinal: 668000
card: "respecgate2"
branch: agent/respecgate2
lane: next
owns:
  - "docs/design/respec-2026-11-30.md"
exclusive: []
contracts: []
result: "Docs only; section 8 updated (no gate, alternatives rejected). Not verified live (design doc)."
evidence: "docs/design/respec-2026-11-30.md section 8"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: user decision 2026-11-30, the gold respec has no unlock gate. Done when: section 8 says so.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Section 8 records the no-gate decision, rejects the unlock alternatives, keeps the cost curve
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
