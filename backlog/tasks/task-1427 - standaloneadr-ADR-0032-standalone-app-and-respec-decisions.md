---
id: TASK-1427
title: 'standaloneadr: ADR 0032 standalone app and respec decisions'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T01:25:00Z'
labels:
  - docs
  - chore
milestone: m-24
dependencies: []
priority: medium
ordinal: 666000
card: "standaloneadr"
branch: agent/standaloneadr
result: "merged on origin/main; ADR 0032 written and indexed in docs/decisions.md. Docs only."
lane: next
ship: on
evidence: "docs only: tools/ci/check.sh and ownscheck pass"
owns:
  - "docs/adr/0032-standalone-app.md"
  - "docs/decisions.md"
  - "docs/adr/0001-container-end-goal-native-dev.md"
  - "docs/adr/0020-proving-ground-and-stat-skill-agency.md"
allow-adr: true
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ADR 0032 written, decisions.md indexed, 0001 and 0020 headers name the amendment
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
