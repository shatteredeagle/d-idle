---
id: TASK-76061
title: 'amapace: where the Amazon levelling time goes (G1 pin d07a200e9c)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-28T10:46:00Z'
labels:
  - docs
  - probe
  - lane-lab
dependencies: []
priority: medium
ordinal: 69470000
card: "amapace"
serves: "evidence"
no_milestone: "G1 Amazon evidence"
branch: agent/amapace
lane: next
verified: U
result: 'docs/probes/amazon-pace-2026-12-28.md written: Amazon arms spend 57-70 pct of minutes in town and 59-63 pct paused by the no-progress failsafe, broke (ammo 0 on 81-93 pct, gold <50 on 86-95 pct), with no attack skill bound; kills per clvl is the same as green arms. Read-only log analysis, not verified live.'
controls: 'read-only analysis of finished arm logs; no game; V/U tags in the doc'
evidence: 'python3 -I over zstdcat of the eight bot.log.zst files (minute, state, boss run, town entry, failsafe lines)'
owns:
  - "docs/probes/amazon-pace-2026-12-28.md"
exclusive: []
contracts: []
updated_date: '2026-12-28 10:50'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator 2026-12-28: Amazon levels far too slowly (clvl 10-16 at the 4000 vmin cap vs Barbarian 19-21); lane-bot takes it as a pilot-pace card; owner decides in the morning whether to stop early.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/probes/amazon-pace-2026-12-28.md: where the time goes (areas, kills per clvl, first 1000 vmin) for the Amazon arms vs a green Sorceress and Assassin arm, V/U tagged, read-only
<!-- AC:END -->
