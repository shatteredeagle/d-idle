---
id: TASK-1813
title: 'navstall: melee blocked-swing memory, watchdog typed park nav_no_progress, nav sweep and clvl 18 gate rerun'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-05T15:41:00Z'
labels:
  - bot
  - bot-fix
dependencies: []
priority: medium
ordinal: 1805000
card: "navstall"
no_milestone: "follow-up of palgate nav stalls"
branch: agent/navstall
lane: next
ship: on
evidence: journal ev=stall cause=nav_no_progress; park code nav_no_progress; no 'combat fight' line repeating 120 s at one spot
verified: U
owns:
  - "internal/combat/commit.go"
  - "internal/combat/fight.go"
  - "internal/combat/blockedswings_test.go"
  - "internal/env/tuning_bot.go"
  - "internal/questboard/resume.go"
  - "internal/questboard/exec.go"
  - "internal/questboard/exec_sm.go"
  - "internal/questboard/sm_reason.go"
  - "data/questboard/resume.json"
  - "internal/bot/navstall.go"
  - "internal/bot/navstall_test.go"
  - "internal/bot/runner.go"
  - "internal/bot/questboard.go"
  - "data/seeds/heldout.json"
  - "docs/probes/nav-stall-2026-12-05.md"
exclusive:
  - "instance:mac-lab"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 diagnosis of seeds 1403 1404 1413 from the cell logs, reproduced on the Mac lab
- [ ] #2 fix with a test that fails first (two classes)
- [ ] #3 progress watchdog typed park cause nav_no_progress with tests (Paladin, Sorceress)
- [ ] #4 before/after nav sweep, runner judged, writes after start 0
- [ ] #5 10 fresh seeds at clvl 18 re-run (paladin_gate_confirm2), Clopper-Pearson and classes
<!-- AC:END -->
