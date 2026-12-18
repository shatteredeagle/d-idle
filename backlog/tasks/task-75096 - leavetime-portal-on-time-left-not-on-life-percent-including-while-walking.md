---
id: TASK-75096
title: 'leavetime: portal on time left, not on life percent (including while walking)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-18T22:06:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-21
dependencies: []
priority: high
ordinal: 69031000
card: "leavetime"
branch: agent/leavetime
lane: next
verified: U
owns:
  - "internal/combat/safety.go"
  - "internal/combat/safetyrule.go"
  - "internal/combat/fighter.go"
  - "internal/combat/classdata/profiles.json"
  - "internal/env/tuning_combat.go"
  - "internal/combat/leavetime_test.go"
  - "data/darklaunch/combat.leaveTime.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Review C (docs/probes/fable-review-fbsafety-2026-12-18.md) finding 1, safereplay (docs/probes/safereplay-2026-12-18.md) and the GS 800-min autopsy: the hero has about 115 life and loses a median 15 points/s before death; median time left from the 40% line is 2.56 s (25% line 1.60 s), the measured cast-to-zone is 2.6 s median (p75 3.5 s); 84% of deaths could not finish a 6 s cast from the 40% line; 51 of 94 GS deaths happen while MOVING (quest travel) where the InFight-gated rules are silent. Change: a time-based trigger: open the portal when time-left = life / recent loss rate falls below the measured cast time plus margin (profile fields with today's behaviour as default; data in classdata/profiles.json, not literals), also on a walking leg (an InFight-independent entry in Fighter.Safety through the castWaived test from guardone), plus the curse-retreat portal (ask in.exposedCast() before TownPortal, fall back to the drink). Depends on guardone (castGuardMode knob, merging after 20:00): start from that branch tree. Ship dark with a data/darklaunch row (combat.leaveTime), enable criteria = paired earned arms (lane-lab, same pin and seeds, Sorceress and Paladin). Two-build tests. safety.go: one card at a time with guardone. Result: merged, not verified live.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 time-left trigger incl. walking leg and curse retreat, profile fields default today, two-build tests, dark knob + darklaunch row
<!-- AC:END -->
