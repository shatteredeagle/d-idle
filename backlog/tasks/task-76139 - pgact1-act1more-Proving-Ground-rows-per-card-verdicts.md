---
id: TASK-76139
title: 'pgact1: act1more Proving Ground rows, per-card verdicts'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-29T11:17:00Z'
labels:
  - docs
  - probe
  - lane-lab
milestone: m-14
dependencies: []
priority: medium
ordinal: 69489000
card: "pgact1"
serves: "evidence"
branch: agent/pgact1
lane: next
verified: U
result: "Doc written from the existing b17 output (ledger, results.json, bot logs, act1more.json). Verdicts: 699 supports closing (4 of 4 Countess rows GREEN); 705 inconclusive (determinism pair not run); 710 inconclusive (AC3 supports, differential not run); 708 does not support (Pala/11 RED on deaths, scenario premise stale); 711 does not support (malus 0 of 4 GREEN, 2 BLOCKED on Sorceress setup). Not verified live by this card; CHEATED/Unverified rows only."
evidence: "docs/probes/pg-act1more-rows-2026-12-29.md; commands: python3 -I over ~/.cache/b17-out/*/ledger.jsonl and results.json, grep of the per-row .bot.log files; no new run"
controls: "read of existing output from the run of 2026-12-29 (CHEATED setups, label Unverified, mechanics only); not a new run, no game started by this card"
owns:
  - "docs/probes/pg-act1more-rows-2026-12-29.md"
exclusive: []
contracts: []
updated_date: '2026-12-29 14:01'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Doc gives a verdict per card for 699, 705, 710, 708, 711 from the countess, andariel.slaughter and tools.malus rows run on origin/main f7fafdfd41, CHEATED/Unverified stated
- [x] #2 Every RED and BLOCKED row is read in its bot log and ledger and flagged real or scenario-stale, with owning-lane cards named
<!-- AC:END -->
