---
id: TASK-1732
title: >-
  monrange: treat Fallen Shamans, Dark Stalker and other blank-rangedtype
  shooters as ranged
status: Done
assignee:
  - pro-runner
created_date: '2026-12-04T19:40:00Z'
updated_date: '2026-12-05T02:26:00Z'
labels:
  - bot
  - bot-fix
  - unverified-live
  - lane-hero
dependencies: []
priority: high
ordinal: 738000
card: "monrange"
no_milestone: "from monfid1 bot findings"
verified: offline
result: "merged, not verified live: offline: Monster.Shooter and ShooterPeak derive from data tables, offline tests only. Earlier result: Monster.Shooter() derives ranged from data (monstats Miss* slots plus skills.txt srvmissile*, Leap excluded by srvstfunc 40, NPC rows excluded); ShooterPeak and kiteThreats use it. Types Fallen/Carver/Devilkin/Dark Shaman, Fetish shamans, Dark Stalker (corruptrogue3), Blood Raven, Andariel, Greater Mummies, Sand Maggots and others that rangedtype left blank. Verified offline only (unit tests, real tables); not verified live."
evidence: "internal/data/monshoot_test.go, internal/combat/monrange_test.go | 2026-12-24 verifybatch1, tip 8c98abb7e5: 0 lines matching kite.*Fallen in P2 and S2 stored Earned logs; P1 6140 not re-read for Fallen Shaman kite lines (plan: 4072 kite lines to join with monster kind); not shown, stays Verify"
owns:
  - "internal/combat/threat.go"
  - "internal/combat/fight.go"
  - "internal/data/monsters.go"
  - "internal/data/monshoot_test.go"
  - "internal/data/skills.go"
  - "internal/data/db.go"
  - "internal/data/schema.go"
  - "internal/combat/monrange_test.go"
exclusive: []
contracts: []
controls: "inputs: stock 1.14d monstats and skills tables (real install, skipped when absent) and synthetic rows; held: combat tuning defaults, Hostiles and kite code paths unchanged; varied: Monster.Shooter() (rangedtype OR a MissA/MissS/MissC slot OR a skill row with a server missile) instead of Ranged; classes: Sorceress and Paladin snapshots; no live run"
lane: "later"
live_check: "earned Paladin run through Cold Plains/Stony Field (Fallen Shamans): grep 'kite' lines naming a Fallen Shaman; success: the hero treats it as ranged (kite or approach logic keyed by Shooter), no melee-only walk into its missiles. Run andyrecert night 2026-12-18 row F run level.fresh-andariel-b-recert-6140 exists as a log source."
lane_note: "kept in Verify: live check still wanted: Shooter() derived ranged threat has only unit tests; no earned-log kite line tied to a Fallen Shaman or Dark Stalker was checked."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
monstats rangedtype is blank for 20 of 53 missile-firing Act 1/2 rows (four Fallen Shamans, Dark Stalker, Blood Raven, Andariel, Greater Mummies, Sand Maggots), so ShooterPeak (threat.go:145) and the kite filter (fight.go:929) treat them as melee. Derive 'shoots' from MissA/skill rows instead of rangedtype. HIGH: matches the owner's observation that the bot mishandles enemies. Source: docs/research/act1-monster-fidelity-2026-12-04.md section 8. Build flexibility: the fix is data (a row or field in the monster table or combat profile), never a monster name or class check in Go; test against the default Sorceress and one other build.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The rule is implemented from data and a unit test covers it for two builds
- [x] #2 The card result says what is verified live and what is not
<!-- AC:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).

Verify batch 2026-12-24 (verifybatch1, tip 8c98abb7e5): 0 lines matching kite.*Fallen in P2 and S2 stored Earned logs; P1 6140 not re-read for Fallen Shaman kite lines (plan: 4072 kite lines to join with monster kind); not shown, stays Verify
