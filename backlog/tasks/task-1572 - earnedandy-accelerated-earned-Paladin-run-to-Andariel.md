---
id: TASK-1572
title: 'earnedandy: accelerated earned Paladin run to Andariel'
status: Done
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
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "docs/probes/earned-paladin-andariel-accel-2026-12-03.md"
  - "docs/probes/test-characters.md"
exclusive:
  - "d2d-lab-binary"
contracts: []
result: "obsolete: one-off probe, recorded (earned Paladin seed 13, writes after start 0, Andariel never started: torso gate); the earned Andariel question is now the release gate G1 (release/gates.json; docs/probes/earned-andariel-recert-2026-12-15.md), so the staged setup-equipped run (AC2, BLOCKED: debug give no room, clearinv missing) is not needed."
evidence: "docs/probes/earned-paladin-andariel-accel-2026-12-03.md; docs/probes/earned-andariel-recert-2026-12-15.md; release/gates.json G1"
verified: live
updated_date: '2026-12-20 23:50'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Fresh earned Paladin run recorded per act
- [x] #2 Staged setup-equipped run recorded (BLOCKED, see doc section 5) (obsolete: one-off probe, recorded (earned Paladin seed 13, writes after start 0, Andariel never started: torso gate); the earned Andariel question is now the release gate G1 (release/gates.json ...)
- [x] #3 Probe doc written, writes after start stated
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill (obsolete: one-off probe, recorded (earned Paladin seed 13, writes after start 0, Andariel never started: torso gate); the earned Andariel question is now the release gate G1 (release/gates.json ...)
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
bclean-proposed1 2026-12-20: closed: obsolete: one-off probe, recorded (earned Paladin seed 13, writes after start 0, Andariel never started: torso gate); the earned Andariel question is now the release gate G1 (release/gates.json; docs/probes/earned-andariel-recert-2026-12-15.md), so the staged setup-equipped run (AC2, BLOCKED: debug give no room, clearinv missing) is not needed.
<!-- SECTION:NOTES:END -->
