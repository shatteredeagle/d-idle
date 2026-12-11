---
id: TASK-25739
title: 'decomp52: Act 1 think differentials replayed at the newest fork heads'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-09T16:50:00Z'
updated_date: '2026-12-10T13:37:00Z'
labels:
  - d2d
  - research
milestone: m-18
dependencies: []
priority: medium
ordinal: 25618000
card: "decomp52"
branch: agent/decomp52
lane: next
verified: U
result: "docs/research/decomp52-act1-head-replay-2026-12-09.md: Act 1 think replay V run at pin, 1208, upstream/main; pin has Fetish 14, nest 1018, Arach 99, all fixed upstream; Arach charge-run finding was a label artifact; no PR candidate; offline"
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "docs/research/decomp52-act1-head-replay-2026-12-09.md"
  - "tools/emu/d52_replay.sh"
  - "tools/emu/d52_patch.py"
  - "tools/emu/d52_count.py"
  - "tools/emu/d52_gen.sh"
  - "docs/research/data/decomp52-counts.txt"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Replay at upstream/main, rebase-20261208 and the lab pin, tabulated per family
- [x] #2 Ranked list of real remaining deviations
<!-- AC:END -->
