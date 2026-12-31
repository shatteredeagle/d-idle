---
id: TASK-76224
title: 'barbdual: Barbarian wears a second one-hand weapon in the off-hand like SoloLeveling, and the stand-in upgrades the main weapon'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-31T14:44:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies: []
priority: high
ordinal: 69547000
card: "barbdual"
serves: "player:barbarian-kills-andariel"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/barbdual
lane: now
verify: live
verified: offline
result: "merged, not verified live: gear pair rule now covers the SoloLeveling Barbarian tables (dualwield.json); main-weapon upgrade cause found in loot rules (hero lane patch in docs/barbdual.md)"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "earned G1 Barbarian row where zone-entry lines show a weapon better than the starting one and Double Swing casts with two weapons held"
started: 2026-12-31
owns:
  - "internal/gear/"
  - "internal/combat/classdata/profiles.json"
  - "internal/combat/gearcheck.go"
  - "docs/barbdual.md"
exclusive: []
contracts: []
evidence: go vet ./internal/gear; go test -p 1 ./internal/gear; scratch leveler ChooseGearFor with real tables
updated_date: '2026-12-31 16:25'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner go 2026-12-31 (lanedec-barbalign TASK-76223, relayed by the coordinator): highest-priority Barb alignment card from the SL-vs-ours table (~/.cache/tick/barb-sl-vs-ours-2026-12-31.md rows B2,B3,B7,F1,F2,G1). Barb G1 retry FAILED (1 kill, 3 misses); owner reads no second weapon as the likely cause. Done when the stand-in dual wields like SL and upgrades its main weapon, offline-tested on two builds; wiring into leveler/bot (bot lane) is reported as a patch, not edited.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 SL G1 closed in docs/barbdual.md with file:line V tags: SL equips Magic+ Mace/Scepter (str req <=118) into slot 4 then 5 when its tier beats the held item; shield and starting weapon score -1 (no tier line), so the second qualifying weapon replaces the shield
- [x] #2 Gear score (stand-in seat only, ADR 0036 item 7; player runs unchanged): for a profile with a dualWield field, a one-hand melee weapon in the off-hand outscores a shield; field lives in classdata profiles.json, no class check in Go
- [x] #3 Main-weapon upgrade path fixed or explained: why zone entries show dmg 3-6 at clvl 9 and 12 (no upgrade), with a test that a better dropped or bought one-hand weapon replaces the starting weapon
- [x] #4 Double Swing/Frenzy become usable (gear.SkillUsable) once two weapons are held; tests against two builds (Barbarian dual wield and one other class whose off-hand stays a shield)
- [ ] #5 Live check: earned G1 Barbarian row where zone-entry lines show a weapon better than the starting one and Double Swing casts with two weapons held (live check)
<!-- AC:END -->
