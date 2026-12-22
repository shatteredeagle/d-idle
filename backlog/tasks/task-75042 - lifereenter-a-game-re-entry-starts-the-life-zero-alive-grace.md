---
id: TASK-75042
title: 'lifereenter: a game re-entry starts the life-zero-alive grace'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T11:47:00Z'
updated_date: '2026-12-18T12:27:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
  - merged-not-verified
milestone: m-21
dependencies: []
priority: medium
ordinal: 69010000
card: "lifereenter"
branch: agent/lifereenter
lane: next
verified: live
result: "Closed 2026-12-20 (cleanup TASK-75229): a re-entry no longer trips the life-zero-alive hard invariant: 0 hits in all 90 earned arm logs (85 on pins with the fix, with about 2500 death re-entries in night-2026-12-18-L alone); the 5 pre-fix logs have none either, so there is no before/after contrast (S). Original result: merged, not verified live. A tick gap of 5 s or more (invReentryGap, the out-of-game stretch of a re-entry) resets zeroSince and sets deadAt, so life-zero-alive gets the 20 s grace; a hero at life 0 on steady ticks still hits. Gap signal, no frame field; a fresh process still has no grace."
evidence: "go test -p 1 ./internal/bot ok; TestInvariantLifeZeroReentry (sorc + pala); cleanup 2026-12-20: grep life-zero in the arm bot logs of night-2026-12-18-L; merge cd1db37435 (agent/lifereenter)"
owns:
  - "internal/bot/invariants.go"
  - "internal/bot/invariants_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From lane-bot's read of Paladin dmgfix 3005 (lab run dir DMG/level.fresh-andariel-b-dmgfix-3005/out, bot.log, 2026-12-18 06:03): after a death (06:03:04) the bot reset the game via farmreset.go:283 ('new game requested'), re-entered at 06:03:14.7 with stats and items not read yet ('zone entry life 0/84', worn set empty), and life-zero-alive hit at 06:03:17 (3 s). The 20 s grace (lifeZeroRespawnGrace, game clock, starts at the last dead tick) cannot cover it: a longer constant only moves the miss. Fix: treat a game (re)entry as a grace start: on the arrival after a relaunch/new game reset m.zeroSince and set m.deadAt = f.now, or gate the row on stats loaded (worn set non-empty or maxLife read this entry). Tests, two builds: a respawn-free re-entry with life 0 for 3 s must not hit; a living hero at life 0 for 3 s mid-game must still hit; the existing respawn test stays. Done when the tests pass (say verified live or not).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 re-entry grace, two-build tests: re-entry no hit, mid-game life 0 still hits
<!-- AC:END -->
