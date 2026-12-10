---
id: TASK-25762
title: 'decomp54: Act 2 think differentials replayed at the newest fork heads'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-09T20:58:00Z'
updated_date: '2026-12-10T13:37:00Z'
labels:
  - d2d
  - oracle
milestone: m-18
dependencies: []
priority: medium
ordinal: 25628000
card: "decomp54"
branch: agent/decomp54
lane: next
verified: U
result: "docs/research/decomp54-act2-head-replay-2026-12-09.md: Act 2 think replay V run, 23 AI rows x 3000: 0 mismatches at upstream/main, rebase-20261208 and line e882f88bd; pin has Baboon 954 and Panther Woman 506 (walk vs run, fixed 43a9c27e1); Summoner and Duriel 0; no PR candidate; offline"
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "docs/research/decomp54-act2-head-replay-2026-12-09.md"
  - "tools/emu/d54_gen.py"
  - "tools/emu/d54_gen.sh"
  - "tools/emu/d54_replay.sh"
  - "tools/emu/d54_count.py"
  - "docs/research/data/decomp54-counts.txt"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Replay of every Act 2 AI at upstream/main, rebase-20261208, the line and the pin
- [x] #2 Ranked real remaining deviations
<!-- AC:END -->
