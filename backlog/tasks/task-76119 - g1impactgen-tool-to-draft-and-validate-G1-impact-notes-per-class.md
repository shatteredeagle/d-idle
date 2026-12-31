---
id: TASK-76119
title: 'g1impactgen: tool to draft and validate G1 impact notes per class'
status: Done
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
branch: agent/g1impactgen
lane: next
verified: U
result: "tools/g1impact.py draft and check added; preflight-local.sh runs check on changed g1-impact notes. Draft for Necromancer pin d07a200e9c vs e4843819f3 reproduced the hand-written note facts (hash 2a03d1f7653c to c5ee7b16c7f8, one removed default-0 knob, 372 commits, 541 files, verdict stays valid tagged J). Offline fixture tests pass; not verified live."
evidence: "python3 -I tools/g1impact_test.py (15 tests, incl. a drafted note run through tools/didle-gate-check.sh: MET and STALE); python3 -I tools/g1impact.py draft --class Necromancer --pin d07a200e9c --main e4843819f3; python3 -I tools/g1impact.py check docs/probes/g1-impact-*.md; tools/preflight-local.sh"
owns:
  - "tools/g1impact.py"
  - "tools/g1impact_test.py"
  - "tools/preflight-local.sh"
exclusive: []
contracts: []
updated_date: '2026-12-29 00:41'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Problem (2026-12-28): after every main move each class (Amazon and Barbarian notes are still to come) needs a G1 impact note and two lane confirmations by hand; one note failed the gate only on wording, because tools/didle-gate-check.sh parses the verdict line with regex 'verdict: *(stays valid|stands)' versus 'must be re-run'. Fix: tools/g1impact.py takes class and pin, lists touched-path classes between pin and origin/main, shows the effcfg row hash at pin versus main, drafts the note, and in preflight validates the verdict line the way the gate check parses it. Done proves: a note drafted by the tool passes didle-gate-check.sh and a misworded verdict fails preflight.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/g1impact.py class+pin prints touched-path classes and effcfg row hash at pin vs main
- [x] #2 The tool drafts the impact note with a verdict line that matches the didle-gate-check.sh regex
- [x] #3 Preflight check rejects a note whose verdict line the gate would not parse, with tests
<!-- AC:END -->
