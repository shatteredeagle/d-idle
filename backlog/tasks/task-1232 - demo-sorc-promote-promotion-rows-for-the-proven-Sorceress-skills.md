---
id: TASK-1232
title: 'demo-sorc-promote: promotion rows for the proven Sorceress skills'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T11:02:00Z'
updated_date: '2026-11-30T00:26:00Z'
labels:
  - bot
  - feature
milestone: m-6
dependencies: []
priority: medium
ordinal: 581000
card: "demo-sorc-promote"
lane: next
ship: on
evidence: docs/probes/sorceress-proof-2026-11-29.md section 3
owns:
  - "data/capabilities/proven.json"
  - "internal/delivery/proven_test.go"
exclusive: []
contracts: []
result: "Done, from live runs (section 6 of docs/probes/sorceress-proof-2026-11-29.md): proven.json rows for Charged Bolt, Ice Bolt, Ice Blast, Frost Nova and Frozen Armor (scenario loadout.sorceress-example-early, seeds 11 to 13 judged, writes 0); TestProvenRowsAreEvidenced wants them lifted and keeps Glacial Spike, Energy Shield, Static Field, Blizzard experimental, Lightning, Chain Lightning, Charge unsupported. Teleport not promoted (not reached)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: proven skills lift to supported through the existing ProvenSkills mechanism. Done when: rows and test land, unproven skills stay as they are.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Rows in data/capabilities/proven.json only for skills GREEN in 2 of 3 zero-write runs
- [x] #2 TestProvenRowsAreEvidenced covers the Sorceress rows
<!-- AC:END -->
