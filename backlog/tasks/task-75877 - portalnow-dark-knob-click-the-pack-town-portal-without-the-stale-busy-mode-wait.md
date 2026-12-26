---
id: TASK-75877
title: 'portalnow: dark knob, click the pack town portal without the stale busy-mode wait'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-26T04:57:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: medium
ordinal: 69402000
card: "portalnow"
no_milestone: "decomp row 25 (lane-decomp 2026-12-26)"
branch: agent/portalnow
lane: next
ship: dark
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "lab pair bot.portalNoWait on vs off (castGuardMode 2 pair setup): the portal opens on the first click, no 'player busy' refusal, shorter decision-to-portal time, deaths not up"
started: 2026-12-25
owns:
  - "cmd/d2bot/d2dwire.go"
  - "cmd/d2bot/d2dwire_test.go"
  - "internal/env/tuning_bot.go"
  - "data/darklaunch/bot.portalNoWait.json"
exclusive: []
contracts: []
knob:
  - "bot.portalNoWait"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator 2026-12-26, lane-decomp row 25 (doc ~/.cache/tick/decomp-row25.md): game.exe has no cast for the pack-click town portal; it opens on the click tick in any player mode (S, V run 108,000 cases), and the current fork source (components/game/world/travel.cpp read_portal, 8bcc0825a) does the same. The bot's busy-mode wait before the click (cmd/d2bot/d2dwire.go d2dPortalWith: portalIdleWait 2 s, busyPMode, errPortalBusy) is therefore stale and costs damage taken while waiting. FIRST verify which d2d binary the lab runs (U): RUN.txt of SXPC6683 names d2d.line20261209-e882f88b-linuxbuild, not the fork commit lane-decomp read; if the line build still drops clicks in a busy mode the knob stays off. The knob changes behaviour, so it ships dark (row data/darklaunch/bot.portalNoWait.json created with this card, owner coordinator); it moves the config hash: CFG ALONE (report tip and hash). The guard question is handled by the existing bot.castGuardMode 2 pair; threatguard is dropped.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Knob bot.portalNoWait (0/1, default 0 = today: the verb waits up to portalIdleWait 2 s while the player mode is busy, then errPortalBusy) with the [dark-launch] marker; 1 clicks at once; dead player still refuses at once (errPlayerDead); the success test (portal object 59 near the player) is kept
- [ ] #2 Tests for two builds/classes (a caster and a melee class) with a fake client: knob 0 identical to today (waits, then errPortalBusy), knob 1 clicks in a busy mode; go vet and go test -p 1 ./cmd/d2bot ./internal/env pass; GOOS=windows go vet ./cmd/d2bot
- [ ] #3 The result says which d2d binary the lab runs (RUN.txt of a recent arm names it: line build d2d.line20261209-e882f88b-linuxbuild in SXPC6683, vs the cmdfeed build lane-decomp read) and whether the line build has the same read_portal rule: tag V or U
- [ ] #4 Live check: lab pair bot.portalNoWait on vs off (castGuardMode 2 pair setup): the portal opens on the first click, no 'player busy' refusal, shorter decision-to-portal time, deaths not up (live check)
<!-- AC:END -->
