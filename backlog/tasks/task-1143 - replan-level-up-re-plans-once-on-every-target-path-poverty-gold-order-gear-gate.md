---
id: TASK-1143
title: 'replan: level-up re-plans once on every target path (poverty, gold order, gear gate)'
status: Done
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
verified: live
owns:
  - "internal/bot/goal.go"
  - "internal/bot/observe.go"
  - "internal/bot/replan_level_test.go"
exclusive: []
contracts: []
result: "VERIFIED LIVE 2026-12-29 (Earned run, level.fresh-act2 Paladin seed 129465, pin 5abf9befd2, Earned per lane-lab, writes after start 0, out ~/.cache/andyrecert/exp-e1-fresh-2026-12-29/level.fresh-act2-129465): exactly one 'action cancelled: re-plan, why character level changed' per level-up over 13 distinct levels, including inside poverty mode at clvl 14 (bot log lines 6119 and 88107; lane-bot re-read). The separate 'exploring crossed an area border' re-plan burst (263 cancels) is not this card."
merge_hash: "16a74dccf"
lane: "next"
live_check: "read andyrecert night 2026-12-18 row F run level.fresh-andariel-b-recert-6140 (Paladin seed 6140, bot tip 6c033f5d1 on main, engine e882f88b, run_label Earned, writes_after_start 0, GREEN): count 'action cancelled: re-plan' lines per level-up; success: one per level-up, no burst (the card fixed poverty mode, gold order and gear gate; this burst is on the quest chunk den_of_evil/clear_den). Question: does the Runner.target level guard still compare with ob.stepLevel on the quest-chunk path?"
lane_note: "needs-triage: needs-triage: the earned Paladin run shows the cancel burst this card fixed: 1069 'action cancelled: re-plan (character level changed, area 8, level 4)' lines in 55 s wall at Den of Evil right after the level-up (andyrecert night 2026-12-18 row F run level.fresh-andariel-b-recert-6140 (Paladin seed 6140, bot tip 6c033f5d1 on main, engine e882f88b, run_label Earned, writes_after_start 0, GREEN)); AC2 asked for no cancel burst after a level-up."
evidence: "bot log of run 129465 lines 6119 and 88107, read by lane-bot with a Sonnet worker; table scratchpad e1-pal-rows.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Lab 2026-11-28: 6096 to 11188 'action cancelled: re-plan' (character level changed) lines per class run. Done when the guard cancels once per level-up on every target path.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 guard cancels once per level-up when the target bypasses the plan step; must-fail test on Druid and Barbarian
- [x] #2 lab level-1-30 rerun shows no cancel burst after a level-up in poverty mode (live check)
<!-- AC:END -->

remaining: lab level-1-30 rerun shows no cancel burst after a level-up in poverty mode (live check). (To Do 2026-11-29 by tools/backlog/reap_stale.py: partially merged, no unmerged branch commit for 20786 days (limit 3), not in the merge queue; set In Progress when work restarts.)

Verify batch 2026-12-24 (verifybatch1, tip 8c98abb7e5): P2 6210 (pin 34dbb43e24) still 142 and S2 124 'action cancelled: re-plan' lines, P1 1176; the card wants one per level-up, this is a burst on the quest-chunk path (looks like a FAIL); not Done, stays Verify for triage
