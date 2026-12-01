---
id: TASK-1468
title: 'necrosummons: why Raise Skeleton and Corpse Explosion do not show in the necromancer CHEATED run'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-01T16:19:00Z'
labels:
  - bot
  - probe
milestone: m-26
dependencies: []
priority: medium
ordinal: 685000
card: "necrosummons"
branch: agent/necrosummons
lane: next
owns:
  - "docs/probes/necro-summons-2026-12-01.md"
  - "internal/combat/"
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
- [ ] #1 Diagnosis of summon grew=false and Corpse Explosion 0 casts, per issue verdict
- [ ] #2 Diagnostics added to summon lines, census read failure logged, tests on two classes
- [ ] #3 One rerun at -parallel 1 (or reason not run) with writes after start 0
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
