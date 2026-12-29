---
id: TASK-13
title: 'd2d-container-soak: 24 h one-slot soak of the d2d container'
status: Done
assignee:
  - live-agent
created_date: '2026-11-04T00:00:00Z'
updated_date: '2026-11-06T16:00:00Z'
labels:
  - container
  - drill
  - parked
  - soak
milestone: m-14
dependencies: []
priority: low
ordinal: 13000
card: "d2d-container-soak"
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "docs/d2d-container-soak.md"
exclusive:
  - "soak-slot:1"
branch: "agent/d2d-container-soak"
agent: "d2d-container-soak"
result: "obsolete: the soak was the gate to end game.exe in the product path (ADR 0009); ADR 0023 ended that, and ADR 0032 made the stand-alone app the product with the container a second packaging (Current truth: d2d container deferred). Closed by backlog cleanup 2026-12-20 (bclean-deferred-dark)."
live: ""
merge_hash: ""
overlap: ""
source: "openspec-final:openspec/changes/d2d-container-soak"
contracts: ["proposed/d2d-container-soak"]
evidence: "docs/adr/0023-fidelity-by-rule-differentials.md; docs/adr/0032-standalone-app.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: L

The one-slot 24 h soak of the d2d container (risks step 10) is the gate that, per ADR 0009, ends Game.exe in the dev and product path. Needs the user's go for the NAS template (step 9). It also carries restart and kill injection for the d2d process.

What changes:
- template and first run by a non-agent per docs/container.md (step 9, user go)
- 24 h one-slot soak with restart and kill injection, memory curve (step 10)
- apply the spec delta when this merges

Parked: the container soak is deferred (ADR 0015 item 5)

Gates (from the card):
- 24 h soak report.txt says PASS with exit 0
- memory curve and periodic d2d restart interval recorded

Source: git tag openspec-final, openspec/changes/d2d-container-soak/ (this task is the copy).

Done when: template and first run by a non-agent per docs/container.md (step 9, user go); 24 h one-slot soak with restart and kill injection, memory curve (step 10); apply the spec delta when this merges (acceptance criteria below).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 1.1 template and first run by a non-agent per docs/container.md (step 9, user go) (obsolete: the soak was the gate to end game.exe in the product path (ADR 0009); ADR 0023 ended that, and ADR 0032 made the stand-alone app the product with the container a second packaging (Current truth: d2d container deferred))
- [x] #2 1.2 24 h one-slot soak with restart and kill injection, memory curve (step 10) (obsolete: the soak was the gate to end game.exe in the product path (ADR 0009); ADR 0023 ended that, and ADR 0032 made the stand-alone app the product with the container a second packaging (Current truth: d2d container deferred))
- [x] #3 1.3 apply the spec delta when this merges (obsolete: the soak was the gate to end game.exe in the product path (ADR 0009); ADR 0023 ended that, and ADR 0032 made the stand-alone app the product with the container a second packaging (Current truth: d2d container deferred))
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Groom 2026-11-06: set Deferred (was Proposed) to match its parked label and the other parked tasks.
<!-- SECTION:NOTES:END -->
