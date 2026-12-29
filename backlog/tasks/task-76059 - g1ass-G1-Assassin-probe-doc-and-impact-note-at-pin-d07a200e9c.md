---
id: TASK-76059
title: 'g1ass: G1 Assassin probe doc and impact note at pin d07a200e9c'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-28T09:15:00Z'
labels:
  - docs
  - probe
  - lane-lab
dependencies: []
priority: high
ordinal: 69468000
card: "g1ass"
serves: "evidence"
no_milestone: "G1 per-class evidence, owner gate"
branch: agent/g1ass
lane: next
verified: U
result: 'Assassin G1 at pin d07a200e9c: 9 GREEN Earned of 9 judged arms, 0 RED, seed 129395 in flight and not counted, writes after start 0; impact note verdict stays valid (Assassin row hash 4f38c2924248 identical at pin and main, 0 default-on value changes). Docs only, not verified live by this card; path-level read J, lane-hero and lane-bot to confirm.'
controls: none (docs only)
evidence: "go run ./cmd/effcfg --scenario level.fresh-andariel-assassin-b --class Assassin at the pin and at origin/main; d2cheat ledger --since-run per arm; git log/diff d07a200e9c..origin/main"
owns:
  - "docs/probes/g1-assassin-2026-12-28.md"
  - "docs/probes/g1-impact-assassin-d07a200e9c-2026-12-28.md"
exclusive: []
contracts: []
updated_date: '2026-12-28 09:17'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator flow: Assassin G1 PASS at d07a200e9c. Model on docs/probes/g1-paladin-2026-12-27.md and g1-impact-paladin-d07a200e9c-2026-12-27.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/probes/g1-assassin-2026-12-28.md with per-seed table incl. writes after start from d2cheat ledger --since-run, the line 'Result: 8 of 10 kills ...'
- [x] #2 docs/probes/g1-impact-assassin-d07a200e9c-2026-12-28.md: touched paths since pin d07a200e9c, effcfg diff of the Assassin row, verdict
<!-- AC:END -->
