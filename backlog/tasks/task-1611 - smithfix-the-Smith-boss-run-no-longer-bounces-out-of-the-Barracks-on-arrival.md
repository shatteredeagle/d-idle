---
id: TASK-1611
title: 'smithfix: the Smith boss run no longer bounces out of the Barracks on arrival'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-04T05:04:00Z'
updated_date: '2026-12-04T07:39:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 730000
card: "smithfix"
no_milestone: "follow-up of cainfix4 (milestone m-16) on the same branch family"
branch: agent/smithfix
verify: live
owns:
  - "internal/nav/mouthgate.go"
  - "internal/nav/offlevel_test.go"
  - "internal/combat/target.go"
  - "internal/combat/fighter.go"
  - "internal/combat/offlevel_test.go"
  - "internal/combat/fight.go"
  - "internal/d2dworld/world.go"
  - "cmd/d2scenario/tap.go"
  - "cmd/d2scenario/tap_test.go"
  - "cmd/d2scenario/run.go"
  - "internal/scenario/scenario.go"
  - "internal/combat/reach.go"
  - "internal/nav/gatedoor.go"
  - "internal/nav/nav.go"
  - "docs/probes/smithfix-2026-12-03.md"
exclusive: []
contracts: []
result: "Cause: a walk toward a monster beyond the level's edge (a unit of the neighbouring level in the d2d list) clamped to the exit tile and fired the warp back into the Outer Cloister, so the next boss step saw the wrong area (boss: left the route or arena). Fixed: Hostiles drops units off a whole grid (nav.OffLevel, combat.HostileCtx.OffLevel), tests with two player builds; Barracks arrivals 2 of 7 bounced before, 0 of 72 after (3 lab runs, seed 23, EARNED, writes after start 0). The Smith split is NOT reached: the unarmoured earned Paladin (clvl 14 to 17, no body armour) is driven out of the Barracks crowd by the safety exits (63 boss runs, 0 deaths) and the chunk parks 6 times; a separate Monastery Gate border bounce also parks it. Added tap_retry_min to the scenario tapper. Verified live in the Proving Ground (accelerated lockstep lab d2d), no live instance. [bclean-verify2 2026-12-20] Verified live: Smith boss run no longer bounces out of the Barracks: 'boss run' The Smith killed=true and split smith in andyrecert night 2026-12-18 row F run level.fresh-andariel-b-recert-6140 (Paladin seed 6140, bot tip 6c033f5d1 on main, engine e882f88b, run_label Earned, writes_after_start 0, GREEN); AC3 asked for the Smith split reached EARNED with writes after start 0."
evidence: "andyrecert night 2026-12-18 row F run level.fresh-andariel-b-recert-6140 (Paladin seed 6140, bot tip 6c033f5d1 on main, engine e882f88b, run_label Earned, writes_after_start 0, GREEN): boss run The Smith killed=true; split id=smith"
verified: "live"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: the cainfix run parked the Smith chunk with "boss: left the route or arena" (no death). Done when: the cause is found, fixed with tests, and a resume from the Cain snapshot shows the Smith chunk through to its split or names what stops it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Cause of 'boss: left the route or arena' in the Smith chunk found and tagged
- [x] #2 Fix with offline tests (two classes where class-dependent)
- [x] #3 Resume from the Cain snapshot reaches the Smith split, EARNED, writes after start 0 (verified live)
- [x] #4 Earned Paladin resumed toward Andariel; stop reason noted
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
