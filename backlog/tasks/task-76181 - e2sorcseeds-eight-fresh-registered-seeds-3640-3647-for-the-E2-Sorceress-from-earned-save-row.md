---
id: TASK-76181
title: 'e2sorcseeds: eight fresh registered seeds (3640-3647) for the E2 Sorceress from-earned-save row'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-30T06:47:00Z'
labels:
  - bot
  - chore
  - lane-bot
dependencies: []
priority: high
ordinal: 69526000
card: "e2sorcseeds"
serves: "evidence"
no_milestone: "seed supply for earned E2 reruns"
branch: agent/e2sorcseeds
lane: next
verify: live
verified: offline
result: Seeds 3640-3647 registered in data/seeds/heldout.d/earned19.json and added to the E2 Sorceress row matrix; merged, not verified live (lane-lab run shows no NO-GO)
live_check: "lane-lab runs the E2 Sorceress rerun on new seeds without NO-GO unregistered"
started: 2026-12-30
owns:
  - "data/seeds/heldout.d/earned19.json"
  - "tools/provingground/scenarios/earnedsave.json"
  - "tools/provingground/golden/setup-banked.tsv"
exclusive: []
contracts: []
evidence: "python3 -I data/seeds/check.py ok; go run ./cmd/d2scenario setup-golden ok; collision check against all heldout.d files and seed-ledger.jsonl: none; lab runs ~/.cache/e2-out/d-arena.andariel.sorceress.from-earned-save-3640 and -3641 (label_basis seed_registered true, writes after start 0)"
updated_date: '2026-12-30 06:48'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The eight seeds of earned16.json (3600-3607) are all used or VOID; lane-lab needs registered seeds for the 76176/76180 rerun. 3620-3627 belong to act2entry.sorceress, so 3640-3647 were checked free in all heldout.d files and in ~/.cache/andyrecert/seed-ledger.jsonl. Coordinator go 2026-12-30.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 earned19.json registers 3640-3647 for sorc-from-earned-save before any run; none of them is in any other heldout.d file or the seed ledger
- [x] #2 arena.andariel.sorceress.from-earned-save matrix lists the new seeds; seed checker and setup golden green; preflight clean
- [x] #3 Live check: lane-lab runs the E2 Sorceress rerun on new seeds without NO-GO unregistered (live check)
<!-- AC:END -->
