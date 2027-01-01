---
id: TASK-1650
title: 'engagefix: melee fights finish: fight completion, no mid-fight cancels, target stickiness, melee back-off'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-04T20:00:00Z'
labels:
  - bot
  - bug
  - lane-bot
dependencies: []
priority: high
ordinal: 738000
card: "engagefix"
milestone: m-17
branch: agent/engagefix
evidence: docs/probes/engagement-fix-2026-12-04.md
verified: offline
result: "Code and offline tests done for all four gaps (fight completion, no mid-fight cancels, target commitment with requeue, melee back-off held in contact), failing-first for Paladin and Sorceress. Measured on seeds 800-807 by card engagemeasure (Mac lab, direction only, CHEATED/IMPOSSIBLE setup, 32 runs, 0 deaths): the commit profile block cut target switches 23.5 to 7 (Paladin) and 21.5 to 8.5 (Sorceress) and Sorceress fights ending with hostiles left 16.8 to 4.3 percent, but kills did NOT get faster: time to 10th kill Paladin +4.6 s (within noise), Sorceress +15 s, Sorceress targets dropped 0 to 2.5 per run because requeue counts as a drop. By the decision rule no speed improvement is claimed: less thrashing, no change in speed. Yield hand-over knobs and the back-off were not exercised by the arena (backoffs=0 in all ticks); their evidence is the offline tests only (U in the arena)."
controls: "see docs/probes/engagement-measure-2026-12-04.md section 2 (ten controls: direction only, seeds 800-807, same engine, one factor, decision rule written before the run)"
board_note: "2026-12-29 E2 run 3610 (Earned): 0 mid-fight cancels, 64 fights, boss killed. Missing: back-off never exercised. Side finding: 23 fights ended end=error with hostiles left (castfirst.go:318)."
owns:
  - "internal/bot/yield.go"
  - "internal/bot/yield_test.go"
  - "internal/bot/engaged.go"
  - "internal/bot/engaged_test.go"
  - "internal/bot/loop.go"
  - "internal/bot/goal.go"
  - "internal/combat/target.go"
  - "internal/combat/fight.go"
  - "internal/combat/commit.go"
  - "internal/combat/commit_test.go"
  - "internal/combat/palprobe_test.go"
  - "internal/combat/classdata.go"
  - "internal/combat/classdata/profiles.json"
  - "internal/env/tuning_bot.go"
  - "cmd/d2bot/behaviors.go"
  - "internal/d2dcombat/rig.go"
  - "internal/bot/runner.go"
  - "internal/combat/fighter.go"
  - "internal/combat/reach.go"
  - "tools/provingground/golden/setup-played.tsv"
  - "data/seeds/heldout.json"
  - "tools/provingground/scenarios/engagement.json"
  - "tools/provingground/engagement_stats.py"
  - "tools/provingground/scenarios/tiers.json"
  - "docs/probes/engagement-fix-2026-12-04.md"
  - "docs/contracts/combat-loop.md"
exclusive: []
contracts:
  - "combat-loop"
updated_date: '2026-12-07 21:47'
lane: "later"
live_check: "lab: labrun BUILDER --lane long --detach --notify -- tools/provingground/run.sh -dir tools/provingground/scenarios -id engage.pack.paladin -class Paladin -seed 800 -repeat 8 -parallel 1, per arm (parent of the first engagefix commit vs main); success: per docs/probes/engagement-fix-2026-12-04.md section 4 decision rule."
lane_note: "kept in Verify: live check still wanted: the before/after arena measurement on seeds 800-807 was never run; engaged pre-emption holds are visible in earned play ('engaged: pre-emption held until the fight is over', 217 level-replan holds in andyrecert night 2026-12-18 row F run level.fresh-andariel-b-recert-6140)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner observation 2026-12-04 (confirmed by docs/research/combat-flow-review-2026-12-04.md): the Paladin is not aggressive, is distracted mid-combat and ignores enemies. Fix by data and profile fields first. Done when each gap has a failing-first test for Paladin and Sorceress and the before/after arena numbers are in the probe doc.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A walking fight ends on kill, unreachable or threat-cleared, bounded by stale rounds and a hard cap (knobs)
- [x] #2 Non-emergency re-plans and routine trips do not cancel an engagement (allow-list as data)
- [x] #3 Target stickiness: commit, adjacent first for melee, blocked swings requeue, unreachable requeued
- [x] #4 Melee back-off breaks contact or is not issued
- [ ] #5 Before/after arena metrics on seeds 800-807
<!-- AC:END -->
