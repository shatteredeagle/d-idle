---
id: TASK-43100
title: 'drillrows: add the six missing 0.1.8 proof drill rows (warriv-nobit, warriv-nightmare, act2.sail, orb-stairs, act4.hop, summit-stairs)'
status: Done
assignee:
  - live-agent
created_date: '2026-12-10T22:00:00Z'
updated_date: '2026-12-10T22:00:00Z'
labels:
  - ops
  - drill
  - lane-lab
dependencies: []
priority: medium
ordinal: 4310000
card: "drillrows"
no_milestone: "data rows for the 0.1.8 proof nights; one-off"
branch: agent/drillrows
lane: next
verified: offline
owns:
  - "tools/provingground/scenarios/questdrill.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-banked.tsv"
exclusive: []
contracts: []
controls: "not a measurement: scenario data only, never run; no game, no memory writes, rows are CHEATED by design and say so in provenance"
evidence: "go test ./cmd/d2scenario ./internal/scenario ok; docs/probes/night-plan-018-proof-2026-12-10.md"
result: "offline-verified: data-only rows, go test ./cmd/d2scenario ./internal/scenario ok 2026-12-20; running the rows is tracked by the cards that name them (Act 3-5 ones are parked behind the freeze)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The 0.1.8 proof nights name six drill rows that do not exist. Add them in the existing pattern of questdrill.json.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria

<!-- AC:BEGIN -->
- [x] #1 Six rows in questdrill.json with setup, class matrix, seeds, budget, assert lines from the cards, provenance CHEATED
- [x] #2 tiers.json entries and setup-banked golden rows regenerated, diff additions only
- [x] #3 effcfg --app --check unchanged, scenario and golden checks green
<!-- AC:END -->

Backlog cleanup 2026-12-20 (bclean-verify5): Verify to Done (offline). offline-verified: data-only rows, go test ./cmd/d2scenario ./internal/scenario ok 2026-12-20; running the rows is tracked by the cards that name them (Act 3-5 ones are parked behind the freeze).
