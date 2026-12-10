---
id: TASK-19901
title: 'macsoakprog: macsoak records progress, disk, relaunches, log and a verdict'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-08T13:33:00Z'
updated_date: '2026-12-10T13:36:00Z'
labels:
  - ops
  - chore
milestone: m-23
dependencies: []
priority: medium
ordinal: 18201000
card: "macsoakprog"
branch: agent/macsoakprog
lane: next
verified: U
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "tools/macsoak.sh"
exclusive: []
result: "tools/macsoak.sh: per sample progress (clvl area kills deaths xp from the bot minute line), disk free, d2d pid count, relaunch total; token redacted; at the end copies d2bot.log, relaunch counts, verdict.txt; --verdict-only DIR. Tested offline with a fake bundle. NOT run on the Mac, not a live soak."
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 macsoak.sh samples clvl/area/kills/deaths, disk free, d2d pids, relaunch lines; copies d2bot.log and writes a PASS/FAIL/UNKNOWN verdict
<!-- AC:END -->
