---
id: TASK-75558
title: >-
  piercepack: pierce rows, a ToHit miss ends the missile in d2d (evidence pack
  P11)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-23T15:14:00Z'
updated_date: '2026-12-23T18:38:00Z'
labels:
  - d2d
  - upstream-pr
  - lane-lab
dependencies: []
priority: medium
ordinal: 69305000
card: "piercepack"
no_milestone: "decomp lane, outside the milestones"
branch: agent/piercepack
lane: next
verified: U
result: 'P11 last-unit rule already upstream (c335bb4fb); NEW d2d deviation: a failed to-hit roll must not end a Pierce row missile (FUN_005adf10 0x5ae0c7). d2d-real vs game.exe: parent 61,695 / 61,734 of 100,000 cases differ (seeds 1 / 7), fix 0 / 0 (508.9k contacts each); mutants M1 M2 M5 killed, M4 equivalent (no blocks in harness); pr_guard 0/0; fork branch fid/pierce-miss-r1 tip a95f4eceb (private remote). PROOF: incomplete (no verifier report, one live drill U, limits L1-L6). Offline, not verified live.'
evidence: 'bash tools/emu/pp_run.sh <test_pierce_miss> 1 100000 <out> on parent and tip builds of the fork; mutants by the same on mutated tip; tools/preflight-local.sh'
owns:
  - "docs/research/pr-pierce-evidence-pack.md"
  - "tools/emu/pp_rows.py"
  - "tools/emu/pp_arrow.py"
  - "tools/emu/pp_run.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
P11: pierce rows and the last-unit rule are already upstream (c335bb4fb); the ToHit miss path (FUN_005adf10 0x5ae0c7) is the open question.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Verdict on pierce rows vs game.exe written (V run)
- [x] #2 d2d-real differential before/after, mutants, pr_guard
- [x] #3 Pack docs/research/pr-pierce-evidence-pack.md with honest PROOF status
<!-- AC:END -->
