---
id: TASK-76031
title: 'g1sorc: G1 Sorceress probe doc (8 of 10 earned, pin d07a200e9c)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-27T23:46:00Z'
labels:
  - docs
  - probe
  - lane-lab
dependencies: []
priority: high
ordinal: 69459000
card: "g1sorc"
branch: agent/g1sorc
no_milestone: "G1 per-class evidence, owner gate"
lane: next
verified: U
result: 'doc written: 8 of 10 kills at pin d07a200e9c (8 GREEN Earned of 9 judged, RED 129355 by invariant potion-not-drunk with the boss killed, 129349 stopped and not judged, writes after start 0); built from run-dir files read on the worker host; no game run; impact note for later commits not written'
evidence: "read results.json, ledger.jsonl, cheats.jsonl and bot logs of the ten arms; ran d2cheat ledger --since-run per arm (0 on all ten); go run ./cmd/leakcheck -mode fail"
controls: TODO
owns:
  - "docs/probes/g1-sorceress-2026-12-27.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator 2026-12-27: G1 Sorceress PASS at pin d07a200e9c, effcfg 0140026caf78. Format follows docs/probes/g1-paladin-current-tip-2026-12.md. Data: ~/.cache/andyrecert/exp-g1-sorc-2026-12-27/ (g1-notes.md, level.fresh-andariel-sorc-b-<seed>/ with run.log, out/results.json, out/ledger.jsonl).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Doc docs/probes/g1-sorceress-2026-12-27.md with per-seed table (label, writes after start from d2cheat ledger --since-run, boss_killed, vmin, wall min, effcfg hash), the line 'Result: 8 of 10 kills ...', 129349 stopped and not judged, impact-note verdict for Sorceress
<!-- AC:END -->
