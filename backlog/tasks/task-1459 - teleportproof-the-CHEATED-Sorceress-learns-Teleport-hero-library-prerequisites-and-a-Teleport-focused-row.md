---
id: TASK-1459
title: 'teleportproof: the CHEATED Sorceress learns Teleport (hero library prerequisites) and a Teleport-focused row'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-01T12:53:00Z'
labels:
  - bot
  - bot-fix
milestone: m-26
dependencies: []
priority: medium
ordinal: 681000
card: "teleportproof"
branch: agent/teleportproof
lane: next
owns:
  - "docs/probes/teleport-proof-2026-12-01.md"
  - "internal/scenario/hero/"
  - "tools/provingground/scenarios/teleportproof.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/"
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
- [ ] #1 Cause found from the TASK-1292 logs
- [ ] #2 hero library buys the prerequisite of a table skill (test, two builds)
- [ ] #3 One seed of the Teleport row run, writes after start 0 (live)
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
