---
id: TASK-1572
title: 'earnedandy: accelerated earned Paladin run to Andariel'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-03T19:30:00Z'
labels:
  - bot
  - probe
  - lane-lab
dependencies: []
priority: high
ordinal: 719000
card: "earnedandy"
no_milestone: "one-off probe run"
branch: agent/earnedandy
lane: next
owns:
  - "docs/probes/earned-paladin-andariel-accel-2026-12-03.md"
  - "docs/probes/test-characters.md"
exclusive:
  - "d2d-lab-binary"
contracts: []
result: "Earned Paladin seed 13, lockstep about 15x, writes after start 0 (EARNED): Blood Raven fixed (park lifted, merc hired), clvl 20 by min 900, but Andariel never started (torso gate: bot never wears body armour; no held-back reason logged). Staged T10/T18 gear run BLOCKED: debug give no room, clearinv missing. Not verified on a real game instance (d2d lab only)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Fresh earned Paladin run recorded per act
- [ ] #2 Staged setup-equipped run recorded (BLOCKED, see doc section 5)
- [x] #3 Probe doc written, writes after start stated
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
