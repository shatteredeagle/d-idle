---
id: TASK-25764
title: >-
  forkflip: switch the lab line to rebase-20261208 (verify, flip, rollback, roll
  plan)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-09T21:13:00Z'
updated_date: '2026-12-10T13:37:00Z'
labels:
  - ops
  - chore
dependencies: []
priority: medium
ordinal: 25629000
card: "forkflip"
no_milestone: "ops chore"
branch: agent/forkflip
lane: next
verified: U
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "docs/probes/fork-flip-2026-12-09.md"
  - "data/seeds/heldout.d/forkflip.json"
  - "docs/research/phase2-interim-results-2026-12-09.md"
result: "Line didle/rebase-20261208 (e1c33aac0) verified on the worker host: unit 24/24; oracle 224 cells, remade and items fail only at the runner default game type (upstream a1eac678a takes ladder uniques in single player), 5000/5000 and 9994/9995 at D2_GAME_TYPE=3; python 23/25 (input_cast_tp_diff 2 known differences as on 1130, cubemake harness arg); lockstep differential smoke old vs new identical monster hash over two seeds. FLIPPED: d2d.current and nightly d2d.lab now the 20261208 build (ops commits 8e959457b, 87b2bcc1d), rollback: ln -sfn d2d.rebase-20261130-d7e6d776-linuxbuild d2d.current in ~/d2d-lab/fork/bin. Re-baseline commands and seeds 3020/3021 registered, not run. Sandbox roll and Mac engine not started (plan in the probe doc). Not verified live in a game run on the new engine beyond the smoke."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Standing owner rule: rebase and switch at a batch boundary. Done when the lab default points at the 20261208 build or the failing test is named.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 line verified (unit, oracle, python verb tests, differential smoke)
- [x] #2 lab default d2d.current repointed, rollback recorded
- [x] #3 re-baseline commands and seed block registered
- [x] #4 sandbox roll plan written
<!-- AC:END -->
