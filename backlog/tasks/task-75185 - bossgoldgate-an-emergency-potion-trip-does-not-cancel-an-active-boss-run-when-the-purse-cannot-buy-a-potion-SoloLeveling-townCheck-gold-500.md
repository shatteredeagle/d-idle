---
id: TASK-75185
title: >-
  bossgoldgate: an emergency potion trip does not cancel an active boss run when
  the purse cannot buy a potion (SoloLeveling townCheck gold > 500)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-20T21:05:00Z'
updated_date: '2026-12-20T22:26:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-14
dependencies: []
priority: medium
ordinal: 69101000
card: "bossgoldgate"
branch: agent/bossgoldgate
lane: next
ship: on
verified: U
evidence: "go test -count=1 -p 1 ./internal/bot ./internal/env ./tools/knobdump (TestBossRunEmergencyTripGates, TestBossTripHeldPurse, Sorceress+Paladin); go run ./tools/knobdump; go run ./cmd/effcfg --app = 9b6a62516890 in release/gates.json; cleanup 2026-12-20: kept Verify, only the running arms RT6186-RT6188 contain the code; no log yet."
result: "merged, not verified live. Cause: an emergency (empty belt) town trip cancelled the running Andariel boss script even when the purse bought nothing or the boss was a few hits from dead (RN6180 8 of 21 attempts, RN6178 boss under 1 percent). Fix: tripState holds an emergency trip while a boss run is active when gold plus stash is below resource.kitPotionGold, or when an alive unique in fight range is under the finish line and hero life is at or above combat.potionEmergencyPct (boss life read from the snapshot already in the guard). Knob combat.bossFinishPct (10, 0 = off, ship on); note kitPotionGold is 30, so gold 49 and 69 of RN6180 are not covered by rule 1 and only rule 2 can help there."
owns:
  - "internal/bot/goal.go"
  - "internal/bot/goal_bossgold_test.go"
  - "internal/bot/loop.go"
  - "internal/env/tuning_combat.go"
  - "docs/knobs.md"
  - "release/gates.json"
exclusive: []
contracts: []
live_check: "RT6186-RT6188 (pin fb48b7cfa, running): \"boss trip held\" lines present, boss runs cancelled from outside with trip reason gold < price = 0, attempts to first kill vs baseline RN6180 19."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
RN6180 (GREEN kill, 2026-12-20): 8 of 21 Andariel boss-run rows were cancelled by 'town trip due', all emergency (belt out of healing potions), two of them with gold 49 and 69 (nothing buyable, a pointless trip). Code: internal/bot/loop.go:1322 cancel(errTripDue) <- tripDueNow (loop.go:1348) <- tripState (goal.go:2124); routine trips already cannot cancel a boss run (goal.go:2134-2136); emergency comes from choresDue (goal.go:518, 546-569). SoloLeveling Misc.townCheck (MiscOverrides.js:307-355) leaves for a missing hp/mp potion only when me.charlvl > 2 AND me.gold > 500 (V-source, lane-bot reading). Change: an EMERGENCY potion trip must not cancel an active boss run when gold + stash < resource.kitPotionGold; with enough gold it still fires. Reads the existing knob, no new knob. internal/bot/goal.go is a HOT file: the integrator is lane-bot, no other branch owns it today. Source: lane-bot bossnocancel analysis 2026-12-20 (the original bossnocancel premise was false).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Unit: bossRun + emergency + gold below kitPotionGold gives tripDueNow false; with gold >= price true; Sorceress and Paladin (two builds)
- [x] #2 go vet + go test -p 1 for internal/bot and every changed package; GOOS=windows vet line from AGENTS.md; tools/preflight-local.sh clean
- [ ] #3 LIVE (lane-lab, U until read): seeds 6186+ on the branch binary: count of boss runs cancelled from outside with trip reason gold < price drops to 0; attempts to first kill vs baseline RN6180 19, controls 94/30/103
- [x] #4 Finish-kill rule (our own refinement, justified by RN6178 16:27:42 boss under 1% cancelled by town trip due and 8 of 21 RN6180 attempts ended by trip-due; SoloLeveling has no equivalent, V-source negative): an emergency trip must not cancel an active boss run when boss life % < combat/boss.finishPct (data, default 10, ship on; reuse a nearer knob if one exists) AND hero life >= combat.potionEmergencyPct (30); two-build test (Sorceress and Paladin); config_hash in gates.json regenerated with effcfg --app if a knob is added
<!-- AC:END -->
