---
id: TASK-94
title: 'fid-quest-andariel: probe plus A:B: Andariel kill, Act 2 entry'
status: Done
assignee:
  - live-agent
created_date: '2026-11-07T18:04:00Z'
updated_date: '2026-11-07T21:55:00Z'
labels:
  - bot
  - drill
  - d2d-levels
  - d2d-monsters
  - fidelity
  - gate
  - parked
milestone: m-2
dependencies: []
priority: low
ordinal: 92000
card: "fid-quest-andariel"
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "docs/probes/fid/fid-quest-andariel.md"
exclusive: []
contracts: []
result: "obsolete: the A:B verdict is replaced by per-rule differentials (ADR 0023) and the Andariel kill and Act 2 entry are measured by earned runs on d2d for gate G1 (release/gates.json; docs/probes/earned-andariel-f6140-2026-12-18.md). Closed by backlog cleanup 2026-12-20 (bclean-deferred-dark). Earlier: paused by direction review D1/D4/D5, 2026-11-07 (docs/research/direction-review.md section 6)"
evidence: "docs/adr/0023-fidelity-by-rule-differentials.md; release/gates.json"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: L

Fidelity matrix rows: PR04. Method/kind: drill. Live game (host time): yes (kill is a soak slot; Gate A bar). Size: L. Fix: bot change if the quest FSM differs; part of the Gate A bar (decisions.md Current truth). Dependencies: TASK-55; fid-boss-skills. Source: docs/research/fidelity-matrix.md; map docs/research/fidelity-cards.md.

Done when: Save with Andariel dead, in Lut Gholein: difficulty unlock, Warriv act change on both sides; tolerance...; Act 2 town layout and waypoint list (scenario 12), Lut Gholein tile mismatch recorded; Statistical check only within tolerance: docs/contracts/fidelity-gate.md gap rule (20 %) (acceptance criteria below).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Save with Andariel dead, in Lut Gholein: difficulty unlock, Warriv act change on both sides; tolerance from internal/fidprobe/rules.json (exact; life/mana/stamina relative 0.5 %), explained differences only via known.json (obsolete: the A:B verdict is replaced by per-rule differentials (ADR 0023) and the Andariel kill and Act 2 entry are measured by earned runs on d2d for gate G1 (release/gates.json; docs/probes/earned-andariel-f6140-2026-12-18.md))
- [x] #2 Act 2 town layout and waypoint list (scenario 12), Lut Gholein tile mismatch recorded (obsolete: the A:B verdict is replaced by per-rule differentials (ADR 0023) and the Andariel kill and Act 2 entry are measured by earned runs on d2d for gate G1 (release/gates.json; docs/probes/earned-andariel-f6140-2026-12-18.md))
- [x] #3 Statistical check only within tolerance: docs/contracts/fidelity-gate.md gap rule (20 %) (obsolete: the A:B verdict is replaced by per-rule differentials (ADR 0023) and the Andariel kill and Act 2 entry are measured by earned runs on d2d for gate G1 (release/gates.json; docs/probes/earned-andariel-f6140-2026-12-18.md))
<!-- AC:END -->
