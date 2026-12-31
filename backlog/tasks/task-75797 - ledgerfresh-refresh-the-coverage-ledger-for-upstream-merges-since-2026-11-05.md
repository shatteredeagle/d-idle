---
id: TASK-75797
title: 'ledgerfresh: refresh the coverage ledger for upstream merges since 2026-11-05'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-25T17:09:00Z'
labels:
  - docs
  - chore
  - lane-decomp
milestone: m-18
dependencies: []
priority: low
ordinal: 69385000
card: "ledgerfresh"
branch: agent/labcards
lane: next
verified: U
owns:
  - "docs/coverage/ledger.tsv"
  - "docs/coverage/rule-coverage.md"
exclusive: []
contracts: []
result: "not started: card only"
partial: true
partial_reason: "card only, no worker briefed yet; the boxes are the work"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the newest ledger.tsv rows are 2026-11-05; upstream has merged the items listed since. Lane note: docs/coverage/ is commons by tools/lanes/lanes.tsv (governed by the card's owns:), tools/coverage/ is lab (the generator is run, not edited); the card is lane-decomp because the evidence comes from upstream merges and decomp traces. Size: about 1 docs session. Done when: ledger rows and the rebuilt rule-coverage.md are committed and the table counts moved.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 ledger.tsv rows added per docs/coverage/README.md (status rules, evidence doc, cases that appear in the doc) for: Diablo D4/D5 (#994), Arach and Fetish (#972), NM/Hell level (#170), 75% velocity (#171), regeneration, boss and minion spawn stats (#157), Radament (#1049, #880), monster block (#1142), corpse experience (#1143), PvP death penalty (#1228), Gidbinn guardian (#1043)
- [ ] #2 Quest rows added (new subsystem or aspect; denominators.tsv change only if the README says so) from upstream's tools/emu/q<NN>_*.py oracles and tests/game quest tests; the ledger has none today
- [ ] #3 rule-coverage.md rebuilt with python3 tools/coverage/coverage.py --write (never hand-edited) and gaps.tsv untouched unless a row it ranks changed
- [ ] #4 tools/preflight-local.sh ends clean; every row cites an existing doc and a case count that appears in it
<!-- AC:END -->
