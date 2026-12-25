---
id: TASK-75215
title: >-
  necroslstart: make sololeveling_necromancer_start the Necromancer default
  until an earned arm proves the summoner better
status: Done
assignee:
  - credit-runner
created_date: '2026-12-20T23:15:00Z'
updated_date: '2026-12-25T21:30:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-14
dependencies: []
priority: medium
ordinal: 69128000
card: "necroslstart"
branch: agent/necroslstart
lane: next
ship: on
evidence: "stored log read 2026-12-25: zstd -dc SXN26709 bot.log | grep 'plan: no plan chosen' -> table sololeveling_necromancer_start clvl 1; SXNB26400 same; SXNC26403 table necromancer_summoner_normal30; git merge-base --is-ancestor f559010e74 cae250f5c8 yes"
verified: live
result: "verified in a stored Earned arm (owner decision 2026-12-25, mechanism assert): fresh Necromancer default verified in an Earned arm: first plan line of SXN26709 (night-2026-12-24-AF, Necromancer, pin cae250f5c8, ledger run_label Earned, writes_after_start 0) reads table=sololeveling_necromancer_start; the opt-in summoner arm SXNC26403 (pin 72b6c347d5, Earned) reads table=necromancer_summoner_normal30. Pin contains f559010e74 and 57e74765ca. Earlier result: merged, not verified live (offline unit tests only): the fresh Necromancer now runs sololeveling_necromancer_start (leveler.freshBuild; owner rule: align with SoloLeveling unless an earned run proves it bad, none has, probe act1-ready-necromancer-2026-12-20 card 3). Supersedes the pin of TASK-74539 "
owns:
  - "internal/gear/gear.go"
  - "internal/plandata/build-necromancer_summoner_normal30.json"
  - "internal/leveler/build.go"
  - "internal/leveler/necrosummoner_test.go"
  - "internal/leveler/palzeal_test.go"
  - "internal/plandata/defaulttables_test.go"
  - "cmd/d2bot/class_test.go"
  - "internal/plandata/build-sololeveling_necromancer_start.json"
  - "release/gates.json"
  - "tools/provingground/golden/setup-played.tsv"
  - "internal/combat/barbshouts_test.go"
  - "internal/combat/tablecover_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/act1-ready-necromancer-2026-12-20.md card 3 (V: the shipping default is ours, not SoloLeveling's; the only comparison was CHEATED arena, 0 of 8 for all arms). Owner rule 2026-12-08 and 2026-12-20: align with SoloLeveling unless proven bad in our earned run. No measured failure of the SoloLeveling table in an earned run exists, so the invented default yields. Flip only the default pointer and the table tag text; keep the summoner as the named opt-in arm (necro-c). Needs necrorecert to measure the two arms. Supersedes the pin of TASK-74539 (necrodefault) on the SoloLeveling-alignment rule; say so in the result.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Unit: the default Necromancer table resolves to sololeveling_necromancer_start; summoner still selectable by name
- [x] #2 Two-build test: Necromancer default and Paladin default unchanged
- [x] #3 Doc line in the table tag: V-source and 'no measured failure of SoloLeveling'
<!-- AC:END -->
