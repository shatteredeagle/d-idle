---
id: TASK-22500
title: 'dmgunits: read monstats damage as percent of the monlvl DM row (opt-in bot.monDmgPct), paired earned rows'
status: Done
assignee:
  - live-agent
created_date: '2026-12-08T19:00:00Z'
updated_date: '2026-12-08T19:00:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: medium
ordinal: 735700
card: "dmgunits"
no_milestone: "user go 2026-12-08: investigate and remediate the monster damage unit finding (dangerscore probe)"
branch: agent/dmgunits
verified: live
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "internal/data/monsterdmg.go"
  - "internal/data/monsterdmg_test.go"
  - "internal/combat/castguard.go"
  - "internal/combat/castguard_test.go"
  - "internal/combat/threat.go"
  - "internal/combat/target.go"
  - "internal/combat/fighter.go"
  - "internal/combat/resource.go"
  - "internal/env/tuning_bot.go"
  - "data/darklaunch/bot.monDmgPct.json"
  - "docs/knobs.md"
  - "cmd/d2scenario/earnedrows_test.go"
  - "tools/provingground/scenarios/levelfresh.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-banked.tsv"
  - "data/seeds/heldout.d/dmgunits.json"
  - "docs/research/monster-damage-units-2026-12-08.md"
evidence: "offline: go test internal/data internal/combat internal/env cmd/d2scenario internal/scenario (golden over extracted rows at two difficulties, two classes, switch off equals the old flat reading); no run launched | docs/probes/dmgunits-paladin-2026-12-18.md: six Paladin pairs seeds 3000-3005, all 12 runs ledger EARNED, writes after start 0, pin 0ecc4857b; Sorceress control seeds 3006-3008 under night-2026-12-18-L/DMGSORC."
result: "Real: the monstats A1/A2/S1/El damage columns are percentages of the monlvl L-DM row (V run, game.exe equals it on 242,220 rows); MonsterDps and ShooterPeak read them as points, 12.5 times too high at Normal monster level 12, median 6.3 over Normal rows, 2.2 Nightmare, 1.1 Hell. Readiness TopHit is NOT affected (it already scales; V read); internal/danger scales physical but not the elemental term (listed, not changed). New data.MonsterHit (table driven, errors name the monster, difficulty or table) and opt-in bot.monDmgPct (default 0: shipped behavior unchanged) for the portal cast guard and bot.shooterKillMin; paired earned rows level.fresh-andariel-b-dmgfix (Paladin 3000-3005) and level.fresh-andariel-sorc-b-dmgfix (Sorceress 3006-3011), expect_label Earned, seeds registered. No knob value keeps today's behavior at the corrected estimate (ratio depends on monster level, 1.2 to 50). Not run: no lab run launched, nothing verified live. | Cleanup 2026-12-20 (bclean-verify4): verified live (Paladin arms): six paired Earned runs of the dmgfix arm against control were run; knob bot.monDmgPct stays default 0 and dark (ledger row data/darklaunch/bot.monDmgPct.json owns the enable decision, not enabled: 15 vs 15 deaths, 14 of 15 dmgfix deaths still follow a cast-blocked skip)."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the dangerscore probe found the damage estimate reads percent columns as points. Done when: the claim is verified against the game's own data, every reader is listed, the correction ships opt-in with paired earned rows, and the knob consequences are stated (docs/research/monster-damage-units-2026-12-08.md).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Claim verified against the extracted tables and game.exe's stat function; every reader of the columns listed
- [x] #2 data.MonsterHit table-driven with golden test over extracted rows (two difficulties); errors name the cause
- [x] #3 bot.monDmgPct opt-in (default 0, zero-diff), dark-launch row, used by the cast guard and the shooter kill-first test
- [x] #4 Paired -b-dmgfix earned rows for Paladin and Sorceress, 6 registered seeds each from 3000, tiers and setup golden rows
- [ ] #5 Live: run both arms and compare refusals, deaths and time to Andariel (not done, no lab run)
<!-- AC:END -->
