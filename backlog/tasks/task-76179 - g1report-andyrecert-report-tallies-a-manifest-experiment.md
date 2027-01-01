---
id: TASK-76179
title: 'g1report: andyrecert report tallies a manifest experiment'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-30T05:41:00Z'
labels:
  - ops
  - feature
  - lane-lab
dependencies: []
priority: medium
ordinal: 69525000
card: "g1report"
serves: "evidence"
no_milestone: "lab tooling 2026-12-30"
branch: agent/g1report
lane: next
verified: U
owns:
  - "tools/provingground/andyrecert.py"
  - "tools/provingground/andyrecert_test.py"
exclusive: []
contracts: []
result: 'andyrecert report --exp DIR tallies a manifest experiment (row, seeds, need N of M, engine from the manifest); verdict GATE G1 (exp) PASS|PARTIAL|FAIL; default unchanged; offline tests, not verified live'
evidence: 'python3 -I tools/provingground/andyrecert_test.py ok; read-only run on the real Sorceress experiment dir: 8 kills, PASS'
updated_date: '2026-12-30 05:41'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 report --exp DIR tallies seeds.json rows with Earned and writes-after-start rules, default behaviour unchanged, tests
<!-- AC:END -->
