---
id: TASK-1635
title: 'pacing: real-time pacing of d.idle (hours at 1x per class)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-04T18:26:00Z'
updated_date: '2026-12-04T19:02:00Z'
labels:
  - docs
  - research
milestone: m-24
dependencies: []
priority: medium
ordinal: 737000
card: "pacing"
branch: agent/pacing
lane: next
evidence: lab minute lines, Mac mini soaks read-only
verified: offline (lab logs and two real-time Mac mini soaks read read-only; no live game)
result: "1 game minute = 1 wall minute at 1x (V, 60 lines per wall hour). Real hours (lab minutes x 1.4 expected, 1.0 floor, 2.0 pessimistic): Paladin clvl 15 gate 9 h, Sorceress clvl 18 gate 22 h; the earned bot never kills Andariel unaided (gate_torso). Top levers: leveler field fix, Fire Ball default, quest-first/merc. Doc: docs/research/realtime-pacing-2026-12-04.md"
controls: "read-only measurement, see doc section 7"
owns:
  - "docs/research/realtime-pacing-2026-12-04.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner asked what d.idle's pace is in real time. Done when: the research doc has the table, norms, levers.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Research doc with game-minute to real-hour table, norms, ranked levers
<!-- AC:END -->
