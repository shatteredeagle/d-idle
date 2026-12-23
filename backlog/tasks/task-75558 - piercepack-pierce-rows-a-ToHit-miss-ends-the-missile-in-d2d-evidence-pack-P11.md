---
id: TASK-75558
title: 'piercepack: pierce rows, a ToHit miss ends the missile in d2d (evidence pack P11)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T15:14:00Z'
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
owns:
  - "docs/research/pr-pierce-evidence-pack.md"
  - "tools/emu/pp_rows.py"
  - "tools/emu/pp_arrow.py"
  - "tools/emu/pp_gen.py"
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
- [ ] #1 Verdict on pierce rows vs game.exe written (V run)
- [ ] #2 d2d-real differential before/after, mutants, pr_guard
- [ ] #3 Pack docs/research/pr-pierce-evidence-pack.md with honest PROOF status
<!-- AC:END -->
