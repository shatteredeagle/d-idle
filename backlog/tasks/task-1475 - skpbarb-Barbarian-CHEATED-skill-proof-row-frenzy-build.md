---
id: TASK-1475
title: 'skpbarb: Barbarian CHEATED skill-proof row (frenzy build)'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-01T17:12:00Z'
labels:
  - bot
  - drill
  - lane-lab
dependencies: []
priority: medium
ordinal: 689000
card: "skpbarb"
no_milestone: "skill proof program m-26"
branch: agent/skpbarb
lane: parked
verify: live
result: "PARTIAL, CHEATED, not a promotion: one run seed 11, writes after start 0, 0 deaths. Double Swing, Battle Orders, Shout cast; Frenzy BLOCKED (setup cannot equip two weapons, bot never equips); Bash, War Cry, Leap Attack, Whirlwind not proven. Build-specific data: barbarian_frenzy_guide, profile barbarian/frenzy. docs/probes/skill-proof-barbarian-2026-12-01.md"
owns:
  - "tools/provingground/scenarios/skpbarb.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/"
  - "docs/probes/skill-proof-barbarian-2026-12-01.md"
  - "docs/probes/test-characters.md"
exclusive:
  - "d2d-lab-binary"
contracts: []
lane_note: "skill proof of the Barbarian, named in the third-class freeze (the Barbarian 0.1.9 card included). Freeze (owner 2026-12-14, AGENTS.md Freeze): no third class; the Paladin and the Sorceress are the two classes worked. Unpark when the owner lifts the third-class freeze (the first class green in an act opens that act for the others)."
updated_date: '2026-12-20 23:50'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

User decision 2026-12-01: every skill proven, CHEATED allowed (mechanics only). Cards TASK-1299/1300/1301.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 scenario row for the barbarian_frenzy_guide build written, validate passes
- [ ] #2 one run, writes after start 0, per-skill result documented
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

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
bclean-proposed1 2026-12-20: parked: skill proof of the Barbarian, named in the third-class freeze (the Barbarian 0.1.9 card included). Freeze (owner 2026-12-14, AGENTS.md Freeze): no third class; the Paladin and the Sorceress are the two classes worked. Unpark when the owner lifts the third-class freeze (the first class green in an act opens that act for the others).
<!-- SECTION:NOTES:END -->
