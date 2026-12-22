---
id: TASK-74613
title: 'andyledger: andyrecert.py report adds best Andariel life percent and Andariel attempts per seed'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-16T16:15:00Z'
labels:
  - ops
  - chore
  - lane-lab
milestone: m-14
dependencies: []
priority: medium
size: S
ordinal: 68864000
card: "andyledger"
branch: agent/board-1221k
result: "not started: card sharpened by board-1221k, work not started"
partial: true
partial_reason: "card sharpened, work not started"
lane: next
verified: U
owns:
  - "tools/provingground/andyrecert.py"
  - "tools/provingground/andyrecert_test.py"
exclusive: []
contracts: []
lane_note: "bclean-todo1 2026-12-20: kept To Do. andyrecert.py still has no best-life or attempts column (V grep); tooling for the G1 earned recert, worker card briefed by the coordinator."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Source: docs/probes/earned-andariel-treatment-2026-12-16.md. Goal: Act 1 reads 8 of 10 earned Andariel kills per class on the shipping engine. proposal 8: the next probe doc should need no log passes by hand. Tooling failure of the lab lane: the coordinator briefs a worker; lane-lab does not edit code.
Worker notes: Files: `tools/provingground/andyrecert.py`, `tools/provingground/andyrecert_test.py` (+ a fixture under tools/provingground/testdata, add it to owns if it is a new path). Evidence doc: docs/probes/earned-andariel-treatment-2026-12-16.md proposal 8.

Done when: the python test passes and the report prints the two columns for the fixture.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 `python3 -I tools/provingground/andyrecert_test.py` passes with a new fixture test: the `report` table (tools/provingground/andyrecert.py `report`, row line near `labels.get`) has a column best Andariel life percent and a column Andariel attempts per seed, read from `ledger.jsonl` and the bot logs of the run dir; a fixture run dir with two attempts shows 2 and the lowest life percent seen.
- [ ] #2 `python3 -I tools/provingground/andyrecert.py report --out <fixture dir> --ledger <fixture ledger>` prints the two columns and the old columns are unchanged (existing tests pass).
<!-- AC:END -->
