---
id: TASK-75242
title: >-
  crowdtrip: a crowd-abandon town trip that makes no progress is broken after N
  virtual minutes
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-21T00:57:00Z'
updated_date: '2026-12-21T02:13:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-14
dependencies: []
priority: high
ordinal: 69134000
card: "crowdtrip"
branch: agent/crowdtrip
lane: next
ship: on
evidence: "mode-no-exit episodes > 1216 s in state resupplying 'Going to town (crowd abandon)': RN6181 7764 virtual s, RG3-6198 6542 virtual s (castGuardMode 3), both arms had killed Andariel and turned RED; tests: go test -count=1 -p 1 -run TestCrowdTrip ./internal/bot, go test ./tools/knobdump, the worker host: go test ./internal/bot ./internal/combat ./internal/env"
result: "merged, not verified live. Cause (V in a rig, U which call blocks live): the 240 s watchdog and the 180 s step timeout cancel the way home, but an action that ignores its context never returns; the guard fires once per action and the escalation runs on the acting goroutine, so nothing ran until the pack killed the hero (stuckReason set, ladder step 0 in the rig). Fix: guard-level breaker bot.crowdTripBreakMin (default 10 virtual min, 0 off) in crowdbreak.go: after that long with no kill or xp in a crowd-abandon trip the guard carries out a town portal cast (Act skips the portal cast guard) when a scroll or tome is carried, else the chicken exit; it runs on every guard look, also after the cancel. Safer variant chosen: no forced walk or fight from the guard."
verified: U
owns:
  - "internal/bot/observe.go"
  - "internal/bot/loop.go"
  - "internal/env/tuning_bot.go"
  - "internal/bot/crowdbreak.go"
  - "internal/bot/crowdtrip_test.go"
  - "docs/knobs.md"
  - "release/gates.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Crowd-abandon town trip stalls 6500-7800 virtual s; the 240 s stuck watchdog for resupplying never fired.
LEVER-FREEZE EXEMPTION (owner decisions 2026-12-20, R3 sec 5.5 rule 2): ONE knob, bot.crowdTripBreakMin (default 10 virtual minutes, 0 = off), named failure: RN6181 (stall 7,764 virtual s, 16:10:28-16:12:00 wall, 'invariant mode-no-exit state=resupplying step="Going to town (crowd abandon)"') and RG3-6198 (6,542 virtual s, 18:56:21-18:57:52 wall, castGuardMode 3); both arms had killed Andariel and turned RED. Panel metric it should move: mode-no-exit episodes over 1216 s in state resupplying per arm group, reading before: 2 of the 3 Andariel-killing arms. Removal date: 14 days after merge (the knob and crowdbreak.go are deleted or promoted to a constant by then, whichever the live reading supports). docs/knobs.md count rises by 1 under this exemption only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Unit (Sorceress and Paladin, fake clock): a crowd-abandon trip with the portal refused and no progress takes the breaker after the knob's minutes and not before
- [x] #2 Progress inside the window resets it; knob 0 = today's behaviour
- [x] #3 A test for the root cause of why stuckCheck did not fire (fails before the fix)
- [x] #4 go vet and go test of internal/bot internal/combat internal/env; knobs.md, gates.json config hash, preflight clean
- [ ] #5 LIVE (lane-lab): zero mode-no-exit episodes over 1216 s in state resupplying in the next arm group
<!-- AC:END -->
