---
id: TASK-76064
title: 'g1dru: G1 Druid probe doc and impact note at pin d07a200e9c'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-28T13:08:00Z'
labels:
  - docs
  - probe
  - lane-lab
dependencies: []
priority: high
ordinal: 69472000
card: "g1dru"
serves: "evidence"
no_milestone: "G1 per-class evidence, owner gate"
branch: agent/g1dru
lane: next
verified: U
result: 'Druid G1 at pin d07a200e9c: 9 GREEN Earned of 10 judged arms, 1 RED (129402, invariant potion-not-drunk, Andariel killed but not counted), writes after start 0 on every arm; impact note verdict stays valid (Druid row hash 15d340ec0a39 identical at pin and main, 0 default-on value changes). Docs only, not verified live by this card; path-level read J, lane-hero and lane-bot to confirm.'
controls: none (docs only)
evidence: "go run ./cmd/effcfg --scenario level.fresh-andariel-dru-b --class Druid at the pin and at origin/main; d2cheat ledger --since-run per arm; git log/diff d07a200e9c..origin/main"
owns:
  - "docs/probes/g1-druid-2026-12-28.md"
  - "docs/probes/g1-impact-druid-d07a200e9c-2026-12-28.md"
exclusive: []
contracts: []
updated_date: '2026-12-28 13:11'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Druid G1 PASS at d07a200e9c (9 GREEN, 1 RED). Model on docs/probes/g1-assassin-2026-12-28.md and its impact note on main.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/probes/g1-druid-2026-12-28.md with per-seed table incl. writes after start from d2cheat ledger --since-run, the line 'Result: 8 of 10 kills ...', RED 129402 named
- [x] #2 docs/probes/g1-impact-druid-d07a200e9c-2026-12-28.md: touched paths since pin d07a200e9c, effcfg diff of the Druid row, verdict
<!-- AC:END -->
