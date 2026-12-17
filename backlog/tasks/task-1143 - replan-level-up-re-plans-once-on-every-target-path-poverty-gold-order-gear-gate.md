---
id: TASK-1143
title: 'replan: level-up re-plans once on every target path (poverty, gold order, gear gate)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-11-28T12:09:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-22
dependencies: []
priority: medium
ordinal: 540000
card: "replan"
lane: next
owns:
  - "internal/bot/goal.go"
  - "internal/bot/observe.go"
  - "internal/bot/replan_level_test.go"
exclusive: []
contracts: []
result: "Not verified live. Cause (V, lab bot logs of run 20261128-052533, all four classes): the guard compared the level with ob.stepLevel, which only the plan step wrote; in poverty mode (also gold order, gear gate) the target bypasses that step, so after a level-up every guard tick cancelled the clearing action until poverty ended. Fix: Runner.target records the level on every reach_level answer. Not build-specific (no class data); test on Druid and Barbarian, both bypass paths, fails without the fix. Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: lab level-1-30 rerun shows no cancel burst after a level-up in poverty mode (live check)."
partial: true
partial_reason: "merged on origin/main (16a74dccf Merge agent/replan: replan: poverty-mode level gua); open box(es) not proven by the 2026-11-30 card sweep, check live or in a follow-up: #2 lab level-1-30 rerun shows no cancel burst after a level-up in poverty"
merge_hash: "16a74dccf"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Lab 2026-11-28: 6096 to 11188 'action cancelled: re-plan' (character level changed) lines per class run. Done when the guard cancels once per level-up on every target path.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 guard cancels once per level-up when the target bypasses the plan step; must-fail test on Druid and Barbarian
- [ ] #2 lab level-1-30 rerun shows no cancel burst after a level-up in poverty mode (live check)
<!-- AC:END -->

remaining: lab level-1-30 rerun shows no cancel burst after a level-up in poverty mode (live check). (To Do 2026-11-29 by tools/backlog/reap_stale.py: partially merged, no unmerged branch commit for 20786 days (limit 3), not in the merge queue; set In Progress when work restarts.)
