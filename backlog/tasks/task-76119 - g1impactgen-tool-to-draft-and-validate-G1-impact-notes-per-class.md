---
id: TASK-76119
title: 'g1impactgen: tool to draft and validate G1 impact notes per class'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-28T23:37:00Z'
labels:
  - ops
  - feature
  - lane-ops
dependencies: []
priority: high
ordinal: 69498000
card: "g1impactgen"
serves: "infra"
no_milestone: "tooling improvements 2026-12-28"
branch: agent/board-tooling1228
lane: next
verified: U
owns:
  - "tools/g1impact.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Problem (2026-12-28): after every main move each class (Amazon and Barbarian notes are still to come) needs a G1 impact note and two lane confirmations by hand; one note failed the gate only on wording, because tools/didle-gate-check.sh parses the verdict line with regex 'verdict: *(stays valid|stands)' versus 'must be re-run'. Fix: tools/g1impact.py takes class and pin, lists touched-path classes between pin and origin/main, shows the effcfg row hash at pin versus main, drafts the note, and in preflight validates the verdict line the way the gate check parses it. Done proves: a note drafted by the tool passes didle-gate-check.sh and a misworded verdict fails preflight.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 tools/g1impact.py class+pin prints touched-path classes and effcfg row hash at pin vs main
- [ ] #2 The tool drafts the impact note with a verdict line that matches the didle-gate-check.sh regex
- [ ] #3 Preflight check rejects a note whose verdict line the gate would not parse, with tests
<!-- AC:END -->
