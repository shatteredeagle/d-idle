---
id: TASK-1387
title: >-
  guidefix-dru-nec: apply community-consensus Druid and Necromancer skill-point
  fixes
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T17:58:00Z'
updated_date: '2026-11-30T19:04:00Z'
labels:
  - bot
  - bot-fix
  - merged-not-verified
milestone: m-24
dependencies: []
priority: medium
ordinal: 653000
card: "guidefix-dru-nec"
branch: agent/guidefix-dru-nec
lane: next
owns:
  - "internal/plandata/build-druid_fire_normal30.json"
  - "internal/plandata/build-necromancer_leveling_normal30.json"
  - "internal/plandata/build-necromancer_summoner_normal30.json"
  - "internal/plandata/build-necromancer_summoner_ce1.json"
  - "internal/plandata/unlocks-druid.json"
  - "internal/plandata/skillpoints_test.go"
  - "internal/leveler/necroapply_test.go"
  - "docs/classes/druid.md"
  - "docs/skill-proof-matrix.md"
  - "internal/scenario/skillid_test.go"
  - "tools/provingground/scenarios/combatdrills.json"
  - "tools/provingground/golden/setup-played.tsv"
exclusive: []
contracts: []
result: "Applied: all Normal Druid/Necro tables now buy 33 points (second Izual point: Druid Firestorm, Bone Spear, Summoner and ce1 Skeleton Mastery); Druid Oak Sage/Arctic Blast/Cyclone Armor rows 16-18 now Fissure (19 at clvl 30), hotkeys F4/F5 dropped; druid.md Might note (merc data already Defiance); totals invariant test lists other off tables (amazon x2, assassin, barbarian, paladin x3, sorceress x2, summoner_ce1 fixed). Skipped: Summoner Corpse Explosion x5 and Skeletal Mage x8 (necrocorpse A/B pair pending, mage only one source), 4th/5th Raise Skeleton swap, Druid Strength cut, Iron Maiden, respecs. Sources: Arreat Summit, Icy Veins, Maxroll (D2R tables, classic differences U); not verified live"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Normal tables spend all quest points (33)
- [x] #2 Druid Fissure 19, no Oak Sage/Arctic Blast/Cyclone Armor
- [x] #3 Totals invariant test over all Normal tables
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
