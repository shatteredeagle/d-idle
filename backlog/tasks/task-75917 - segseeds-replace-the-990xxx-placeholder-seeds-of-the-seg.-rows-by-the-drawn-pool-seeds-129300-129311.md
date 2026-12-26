---
id: TASK-75917
title: >-
  segseeds: replace the 990xxx placeholder seeds of the seg.* rows by the drawn
  pool seeds 129300-129311
status: Done
assignee:
  - credit-runner
created_date: '2026-12-26T16:53:00Z'
updated_date: '2026-12-26T17:42:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: high
ordinal: 69413000
card: "segseeds"
no_milestone: "segrows follow-up (coordinator 2026-12-26)"
branch: agent/lab-segseeds-2026-12-26
lane: next
verified: U
owns:
  - "tools/provingground/scenarios/segments.json"
exclusive: []
contracts: []
result: "segments.json seeds replaced by the drawn pool seeds 129300-129311; validate and smoke pass; seedpool status shows 12 spent. Not verified live: the Barbarian live pass is the next step (lane-lab), not in this card."
evidence: "go run ./cmd/d2scenario validate (ok 456 scenarios, 103 behaviours); go run ./cmd/d2scenario smoke (static 456, prep 4, ledger 4, blocked 0); python3 -I tools/provingground/seedpool.py status (spent 12, unspent 388). setup-golden not run (no goldens written)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Card-only data follow-up of segrows: the real seeds are drawn from the labpool; the placeholders must go before any run (a placeholder seed reads Unverified).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 segments.json matrix seeds: paladin 129300-129302, sorceress 129303-129305, barbarian-6807 129306-129308, barbarian-6814 129309-129311 (drawn with seedpool.py draw seg-rows-2026-12-26, manifest sha256 8693b063fa5e01a6102541d845bb58a959737fe4fd41fabd7d07d7850c858568, ledger ~/.cache/andyrecert/seed-ledger.jsonl); NOT REGISTERED notes removed; go run ./cmd/d2scenario validate and smoke pass
- [x] #2 recipecheck/seedpool see the seeds as drawn (seedpool.py status shows 12 spent); the live Barbarian pass (lane-lab) is the next step
<!-- AC:END -->
