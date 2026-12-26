---
id: TASK-75880
title: >-
  onehand2h: a 1or2handed weapon counts as a one-hander for the pair kit (knob
  items.oneHand2h, dark)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-26T06:40:00Z'
updated_date: '2026-12-26T21:34:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies: []
priority: medium
ordinal: 69402000
card: "onehand2h"
no_milestone: "decomp verify q4 finding 2026-12-26, coordinator"
branch: agent/onehand2h
lane: next
ship: dark
verified: U
result: 'merged, not verified live; knob items.oneHand2h default 0 (dark; the brief named gear.oneHand2h but a new Tuning group is bot/core lane, so the knob sits in the hero-owned items group). gear.SecondWeaponFor(build, clvl, e, pack, oneHand2h) = SecondWeapon when off; on, a weapons.txt 1or2handed base (new Base.OneOrTwo, MinDam, MaxDam, additive; older table caches lack them, then no change; d2tables --force) is a one-hander as main hand and second weapon for a class listed true in internal/gear/onehand2h.json (data: Barbarian; unknown class = error naming it); true two-handers still skipped; gear.OneHandAvgDamage for ranking. SkillHandsOK needed no change (item types only, V decomp80). Equips on its own only when gear.decisions = bot (legacy drills), else advice (bot/leveling.go gearStep). Wiring for the bot lane: leveler pairOffhand (score.go:~418 filters !c.TwoHanded, :431 calls SecondWeapon) must pass Tune.Items.OneHand2h to SecondWeaponFor, accept a 1or2handed Cand when on, and score it with OneHandAvgDamage; shop PlanBuysFor follows through ChooseGearFor. Per-hand damage U.'
evidence: 'go test -short -count=1 -p 1 ./internal/gear ./internal/env ./tools/knobdump ./internal/effcfg (no tables and with tables); tests TestSecondWeaponForOneHand2h (Barbarian + Paladin control), TestSecondWeaponForUnknownClass'
owns:
  - "internal/gear/tables.go"
  - "internal/gear/gear.go"
  - "internal/gear/onehand2h.go"
  - "internal/gear/onehand2h.json"
  - "internal/gear/onehand2h_test.go"
  - "internal/env/tuning_items.go"
  - "internal/env/tuning_items_test.go"
  - "data/darklaunch/items.oneHand2h.json"
  - "docs/knobs.md"
  - "release/gates.json"
exclusive: []
contracts: []
knob:
  - "items.oneHand2h"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: decomp verify q4 B2: gear.go skips every TwoHanded base, so the 18 weapons.txt 1or2handed rows are never kit candidates for a Barbarian pair kit. Done when: the knob (default 0) lets them in; the bot wiring is a bot-lane card.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 knob items.oneHand2h default 0: SecondWeapon and NeedsPair behave exactly as today
- [x] #2 knob 1: a Barbarian Double Swing pair accepts a 1or2handed base as one-hander (class rule from data)
- [x] #3 two-build rig test (Barbarian, Paladin control) green; darklaunch row, knobs.md, config_hash re-pinned
<!-- AC:END -->
