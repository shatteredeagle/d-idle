---
id: TASK-76060
title: 'g1ass2: amend the G1 Assassin probe doc to 10 of 10 (seed 129395)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-28T09:42:00Z'
labels:
  - docs
  - probe
  - lane-lab
dependencies: []
priority: medium
ordinal: 69469000
card: "g1ass2"
serves: "evidence"
no_milestone: "G1 per-class evidence follow-up"
branch: agent/g1ass2
lane: next
verified: U
result: 'merged doc only, not a live run: probe doc now reads 10 GREEN Earned of 10 judged arms, 0 RED, writes after start 0 in total; 129395 added (virtual 1364.3 min, clvl 20, 15 deaths, effcfg 0c441c62c36d)'
evidence: 'read 129395 out/results.json, ledger.jsonl, cheats.jsonl, effcfg.json and the zstd bot log; ran d2cheat ledger --since-run level.fresh-andariel-assassin-b_Assassin_129395 (writes after start: 0)'
controls: 'the doc cites only read-only reads of finished arm files; Result prefix kept for the gate marker regex'
owns:
  - "docs/probes/g1-assassin-2026-12-28.md"
exclusive: []
contracts: []
updated_date: '2026-12-28 09:43'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator 2026-12-28: amend the merged Assassin probe doc from 9 GREEN + 129395 in flight to the full 10 GREEN. Keep the line starting exactly 'Result: 8 of 10 kills' (gate marker).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/probes/g1-assassin-2026-12-28.md counts 129395 (GREEN Earned) with writes after start from ledger and d2cheat; Result line stays 'Result: 8 of 10 kills, 10 GREEN Earned of 10 judged arms ...'
<!-- AC:END -->
