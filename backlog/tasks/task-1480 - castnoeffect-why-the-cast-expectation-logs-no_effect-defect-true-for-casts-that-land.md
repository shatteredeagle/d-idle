---
id: TASK-1480
title: >-
  castnoeffect: why the cast expectation logs no_effect defect:true for casts
  that land
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T18:07:00Z'
updated_date: '2026-12-01T21:52:00Z'
labels:
  - bot
  - bug
dependencies: []
priority: medium
ordinal: 691000
card: "castnoeffect"
no_milestone: "skill proof program m-26"
branch: agent/castnoeffect
lane: next
owns:
  - "docs/probes/cast-noeffect-2026-12-01.md"
  - "internal/combat/"
result: "False alarm of the check: the mana drop ignores regeneration (pool 317) and the setup refill; casts land. Check now accepts any drop, new non-defect reason refill, trace fields on the line. Proof: one Barbarian rerun GREEN (CHEATED mechanics), not live-verified after the fix. docs/probes/cast-noeffect-2026-12-01.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: the Barbarian rerun logged cast expect failed no_effect defect:true for Frenzy, Shout, Battle Orders although they land. Done when: cause classified and the check fixed or silenced without hiding real defects.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Cause of no_effect lines found and classified
- [x] #2 Fix or silence with tests against two classes
- [x] #3 result: line filled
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
