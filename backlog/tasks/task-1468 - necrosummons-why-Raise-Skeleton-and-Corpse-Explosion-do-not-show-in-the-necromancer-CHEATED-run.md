---
id: TASK-1468
title: >-
  necrosummons: why Raise Skeleton and Corpse Explosion do not show in the
  necromancer CHEATED run
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T16:19:00Z'
updated_date: '2026-12-01T16:52:00Z'
labels:
  - bot
  - probe
  - merged-not-verified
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
result: "Not verified live beyond one rerun (RED as before, writes after start 0). Summons never grow because the census is blind: the row starts d2d without --read-combat and the snapshot cannot see owned minions; Corpse Explosion is never reached because a summon stays wanted. Row fix (needs read.minions) belongs to skpround2. Added summon log fields and a once-only census read failure line; go test internal/combat green."
evidence: "log line combat minion read failed in the rerun; docs/probes/necro-summons-2026-12-01.md"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: the skpround2 necromancer run showed summon lines with grew=false and no Corpse Explosion. Done when: each issue has a verdict (bot/data bug, d2d limit or setup) in docs/probes/necro-summons-2026-12-01.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Diagnosis of summon grew=false and Corpse Explosion 0 casts, per issue verdict
- [x] #2 Diagnostics added to summon lines, census read failure logged, tests on two classes
- [x] #3 One rerun at -parallel 1 (or reason not run) with writes after start 0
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
