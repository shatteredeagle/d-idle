---
id: TASK-729
title: 'dlv-stance-pack: stance insidePack: stand in the pack and cast in place'
status: Done
assignee:
  - live-agent
created_date: '2026-11-21T04:43:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
milestone: m-17
dependencies: []
priority: medium
parent_task_id: TASK-1331
ordinal: 352000
card: "dlv-stance-pack"
owns:
  - "internal/combat/"
  - "data/capabilities/"
exclusive: []
contracts: []
result: "Offline only, NOT verified live. Stance kind insidePack (stance.go packPlan): stand StandOff subtiles from the pack centroid, cast in place, leave on LeaveSurround in contact or low life; rows on the hammerdin and poisonnova profiles (data, source U). Knob combat.deliveryUpkeep 0/1/2 (existing dark-launch row); knob 2 waits for the survival model contact archetype (R6). Tests: Paladin hammerdin + Necromancer poisonnova. No literal added. Blessed Hammer capability row NOT corrected and War Cry not made main: H1 live look and A6 verdict pending (checklist in report). Scenario combat.hammer-in-pack: stepping part offline, hits/mana/aura uptime need live. Remaining (live): AC 2 live look H1, AC 3 A6 verdict, AC 6 race gate x20 on the worker host."
lane: next
partial: true
partial_reason: "merged on origin/main (555650c52 Merge agent/dlvwave3: dlvwave3: aim-corpse (TASK-7); open box(es) not proven by the 2026-11-30 card sweep, check live or in a follow-up: #2 Live look H1 recorded or listed as a ready checklist; #3 A6 verdict before War Cry; #6 go test -race -count=20 on touched packages; tools/ci/check.sh, contra"
merge_hash: "555650c52"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: L

Design: docs/design/fable-review-2026-11-21/combat-engine-d-cards.md (user-approved 2026-11-21, all Q1-Q11 as recommended). Self-centred insidePack stance after one live look (H1, Q8); Blessed Hammer row corrected; novas and War Cry usable as main. Survival model contact archetype must judge before knob 2; owns capabilities.json only after dlv-aim-point merges. Depends on dlv-rotation, dlv-upkeep-state, dlv-aim-point.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Scenario combat.hammer-in-pack (offline part)
- [ ] #2 Live look H1 recorded or listed as a ready checklist
- [ ] #3 A6 verdict before War Cry
- [x] #4 Two builds tested (Paladin + Sorceress), no class or skill literal added, literal count reported in result (may only fall)
- [x] #5 Knob combat.delivery.<driver> 0/1/2 where a driver ships; rollback is the knob
- [ ] #6 go test -race -count=20 on touched packages; tools/ci/check.sh, contracts/backlog checks and leakcheck clean
<!-- AC:END -->

remaining: Live look H1 recorded or listed as a ready checklist; A6 verdict before War Cry; go test -race -count=20 on touched packages; tools/ci/check.sh, contracts/backlog checks and leakche. (To Do 2026-11-29 by tools/backlog/reap_stale.py: partially merged, no unmerged branch commit for 8 days (limit 3), not in the merge queue; set In Progress when work restarts.)
