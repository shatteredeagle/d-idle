---
id: TASK-75067
title: 'deathholdfarm: a held level goal keeps farming below the death areas'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-18T15:32:00Z'
updated_date: '2026-12-18T21:10:00Z'
labels:
  - bot
  - bot-fix
  - lane-core
milestone: m-21
dependencies: []
priority: high
ordinal: 69018000
card: "deathholdfarm"
branch: agent/deathholdfarm
lane: parked
lane_note: "owner 2026-12-26 (popup): outcome not measured: reopen when a recipe night or door bench measures its metric (live_check) within the ten-card outcome cap"
verified: U
result: "merged, not verified live. A ReachLevel goal at MaxDeaths is no longer paused: it stays active (the corpse decision still sees a goal), farms where the planner and the bot's death-spiral ban allow, with a rest marker (ResumeAt, lock) that clears on a level up or the timer; other goal types unchanged. The area ban is the bot's existing spiral breaker (V by code read), the manager has no area list. Arm check, to read from the next earned runs: idle minute share (steps Stopped) and deaths per 100 game minutes. Risk: more play means more absolute deaths per run."
evidence: "go test -p 1 ./internal/goals (TestDeathHoldLevelGoalKeepsFarming, Sorceress and Paladin, level up and timer); preflight-local; cleanup 2026-12-20: kept Verify, offline tests pass and the code is on main, but no arm analysis of idle share or deaths per 100 minutes exists in the cache; relabelled lane-bot to lane-core (owns internal/goals/ is core by tools/lanes/check.py)."
owns:
  - "internal/goals/manager.go"
  - "internal/goals/manager_test.go"
exclusive: []
contracts: []
live_check: "Earned arm with a level goal that reaches MaxDeaths: idle minute share (steps Stopped) and deaths per 100 game minutes against a pair on the previous pin; read in the next Sorceress and Paladin night arms."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/probes/fable-review-fbrecover-2026-12-18.md finding F2 (branch agent/fbrecover, merged). OWNER DECISION 2026-12-18 (popup, option 1): after MaxDeaths (5, internal/goals/settings.go:16) a level goal no longer idles in town for 15 min doubling to 2 h (3642 of 9133 game minutes, 40% of three runs): during the rest the death areas of the hold are banned and the level goal runs, farming the highest allowed zone, as the non-level branch already does (manager.go:384). The hold still ends on a level up or the timer. This overrides the 'nobody may be there' idle rest for level goals (owner choice). Acceptance: (1) test: a level goal with 5 deaths keeps farming outside the banned death areas and the hold ends on a level up and on the timer, two builds; (2) the corpse decision no longer reads 'no goal' because of the hold (37 of 199 decisions in review D); (3) result names the arm check: idle 'minute' share per run (steps 'Stopped') and deaths per 100 game minutes, to be read from the next earned runs; a risk note: more play means more absolute deaths per run. Goals of other types unchanged. Result says merged, not verified live until an earned run shows the idle share.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 level goal farms outside banned death areas during the hold, ends on level up or timer, two-build test
- [x] #2 corpse decision not 'no goal' because of the hold
<!-- AC:END -->
