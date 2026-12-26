---
id: TASK-75892
title: 'segrows: S2 segment scenario rows from earned saves (Act 2 entry, Barbarian clvl 19 start) so one answer takes minutes'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-26T13:49:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: high
ordinal: 69406000
card: "segrows"
no_milestone: "lab cards of the first recipe night; plan action 9"
branch: agent/lab-cards-2026-12-26d
lane: next
verified: U
owns:
  - "tools/provingground/scenarios/segments.json"
  - "tools/provingground/golden/setup-segments.tsv"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision 2026-12-26: long fresh 6000-minute arms cost hours for little; plan action 9 (docs/research/test-scope-plan-2026-12-25.md section 8 row 9). Replace fresh long arms for Amazon/Barbarian fixes (ammofirst, ammowire, portalnow, beltstrip) with segment rows from earned saves so one answer takes minutes. Rows must be Earned-capable (no gameplay writes after start) and registered seeds only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 tools/provingground/scenarios/segments.json holds S2 rows: Paladin and Sorceress/Necromancer/Amazon/Barbarian from the earned Act 2 entry save (existing earned-save rows reused where they exist) and a Barbarian from an earned clvl 19 start; each row has a budget under 90 virtual minutes, asserts on the segment's own lines (Andariel/Act 2 entry, supply visit, no character died) and its earned-save provenance; go run ./cmd/d2scenario validate and smoke pass
- [ ] #2 the Proving Ground setup golden files for the new rows are written (tools/provingground/golden/setup-segments.tsv) and one live pass of the Barbarian segment on the worker host reports label and writes after start
<!-- AC:END -->
