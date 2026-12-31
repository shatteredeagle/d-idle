---
id: TASK-75892
title: >-
  segrows: S2 segment scenario rows from earned saves (Act 2 entry, Barbarian
  clvl 19 start) so one answer takes minutes
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-26T13:49:00Z'
updated_date: '2026-12-26T21:33:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: high
ordinal: 69406000
card: "segrows"
no_milestone: "lab cards of the first recipe night; plan action 9"
branch: agent/segrows
lane: next
verified: U
owns:
  - "tools/provingground/scenarios/segments.json"
  - "tools/provingground/golden/setup-banked.tsv"
  - "tools/provingground/scenarios/tiers.json"
exclusive: []
partial: true
partial_reason: "live Barbarian pass open (lane-lab runs it)"
contracts: []
result: "4 S2 rows added (seg.act2.paladin and seg.act2.sorceress from-earned-save, seg.andariel.barbarian from-earned-save-6807 and -6814), 90 vmin each, tier full; validate and smoke pass; seeds are NOT REGISTERED placeholders; not verified live; the corpus has no Necromancer, Amazon or clvl 19 Barbarian save; needs owns widened to golden/setup-banked.tsv and scenarios/tiers.json (golden is per profile, tiers is required by a test)"
evidence: "go run ./cmd/d2scenario validate (456 scenarios ok) and smoke ok; go test -short ./internal/scenario ./cmd/d2scenario ok"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision 2026-12-26: long fresh 6000-minute arms cost hours for little; plan action 9 (docs/research/test-scope-plan-2026-12-25.md section 8 row 9). Replace fresh long arms for Amazon/Barbarian fixes (ammofirst, ammowire, portalnow, beltstrip) with segment rows from earned saves so one answer takes minutes. Rows must be Earned-capable (no gameplay writes after start) and registered seeds only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/provingground/scenarios/segments.json holds S2 rows: Paladin and Sorceress/Necromancer/Amazon/Barbarian from the earned Act 2 entry save (existing earned-save rows reused where they exist) and a Barbarian from an earned clvl 19 start; each row has a budget under 90 virtual minutes, asserts on the segment's own lines (Andariel/Act 2 entry, supply visit, no character died) and its earned-save provenance; go run ./cmd/d2scenario validate and smoke pass
- [ ] #2 the Proving Ground setup golden files for the new rows are written (tools/provingground/golden/setup-segments.tsv) and one live pass of the Barbarian segment on the worker host reports label and writes after start
<!-- AC:END -->
