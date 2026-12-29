---
id: TASK-76078
title: 'g1necro: G1 Necromancer probe doc and impact note at pin d07a200e9c'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-28T17:47:00Z'
labels:
  - docs
  - probe
  - lane-lab
milestone: m-14
dependencies: []
priority: high
ordinal: 69480000
card: "g1necro"
serves: "evidence"
branch: agent/g1necro
lane: next
verified: U
result: "G1 Necromancer at pin d07a200e9c: 8 of 8 judged arms GREEN Earned (129408-129415), 0 RED, writes after start 0; 129416/129417 pending at drafting; row hash 2a03d1f7653c identical at pin and main, verdict stays valid. Docs only, not verified live by this card."
evidence: "d2cheat ledger --since-run per arm (0); go run ./cmd/effcfg --scenario level.fresh-andariel-necro-b --class Necromancer at pin and origin/main (cmp clean); git diff --numstat d07a200e9c..origin/main"
controls: "Eight judged arms read from results.json, ledger.jsonl, bot logs and d2cheat ledger --since-run; effcfg compared at pin and main; no game run"
owns:
  - "docs/probes/g1-necro-2026-12-28.md"
  - "docs/probes/g1-impact-necro-d07a200e9c-2026-12-28.md"
exclusive: []
contracts: []
updated_date: '2026-12-28 17:49'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/probes/g1-necro-2026-12-28.md with per-seed table incl. writes after start from d2cheat ledger --since-run, the line 'Result: 8 of 10 kills ...', any RED named
- [x] #2 docs/probes/g1-impact-necro-d07a200e9c-2026-12-28.md: touched paths since pin d07a200e9c, effcfg diff of the Necromancer row, verdict
<!-- AC:END -->
