---
id: TASK-76138
title: 'pgrows: cain, board and nav Proving Ground rows, per-card verdicts'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-29T10:45:00Z'
labels:
  - docs
  - probe
  - lane-lab
milestone: m-14
dependencies: []
priority: medium
ordinal: 69489000
card: "pgrows"
serves: "evidence"
branch: agent/pgrows
lane: next
verified: U
controls: "no run made: read of existing output; the source rows ran CHEATED, Unverified, one host at pace 15 to 30, bot f7fafdfd41, engine e882f88b, seeds 11 and 3, writes after start 0"
owns:
  - "docs/probes/pg-cain-board-nav-rows-2026-12-29.md"
exclusive: []
contracts: []
result: "Doc written from a read of the 2026-12-29 Proving Ground output (lab-b3, main f7fafdfd41; CHEATED setups, Unverified, writes after start 0). 30 GREEN, 31 RED, 3 PENDING rows; per-card verdicts for 11 cards, every RED read in its bot log (real: cain.cage Sorc 3; stale: prereq-not-accepted, board.sm API rows, hold.restock; unknown: persist-restart, nav.barracks-return). Not verified live by this card; no new run."
evidence: "read of ~/.cache/b18-out, b18b-out, b21-out, b22-out, b22b-out ledgers and bot logs; scenario JSON board.json, cain.json, navexit.json, evidence.json; not a new run"
updated_date: '2026-12-29 14:01'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Doc gives a verdict per card for 1103, 680, 709, 643, 1120, 781, 738, 1106 #3, 1102, 1141, 75939 from the rows run on origin/main f7fafdfd41, with CHEATED/Unverified stated
- [x] #2 Every RED row is read in its bot log and ledger and flagged real or scenario-stale, with the scenarios that need a card to the owning lane named
<!-- AC:END -->
