---
id: TASK-75502
title: >-
  gsmana: mana pool and recovery in the derived score against the main attack's
  mana per second
status: Done
assignee:
  - credit-runner
created_date: '2026-12-23T05:50:00Z'
updated_date: '2026-12-23T12:03:00Z'
labels:
  - bot
  - feature
  - lane-hero
milestone: m-14
dependencies:
  - TASK-75499
priority: medium
ordinal: 69279000
card: "gsmana"
branch: agent/gsmana
result: 'merged, not verified live; agreement of the derived mana terms vs SoloLeveling 93.1% over 28 shipped builds (1515 of 1628 decisive pairs; default Score arm is 97.1% on 31 builds); per build 90.7% (assassin_leveling, assassin_trapsin) to 94.7% (amazon, barbarian, paladin_smiter, paladin_start); none below 90%; not derivable (excluded): barbarian_singer (no damage skill with a rate), druid_fury (Fury has no mana row), druid_rabies (no frame data), all errors naming them. Disagreeing pairs beyond the 5 already in the default arm (res-fire-near-cap, res-negative, both V: SL clamps resists differently): ring-regen and belt-regen-vs-def on almost every build (10 percent mana recovery is worth 2 to 6 points derived against SL''s 22: +10 percent of natural regen over a window is a few mana, SL''s 2.2 per point is a hand constant; ours-right unknown, U: regen rate, window and kills are test assumptions) and ring-fhr-vs-mana on 5 builds (derived +40 mana beats FHR 10 where the attack is mana bound; U). Two classes tested: Sorceress cold (Ice Blast 13 mana per 0.52 s, mana bound over 60 s: +40 mana 18.7) and Paladin smiter (Smite 2 mana, sustained, worth 0); hammerdin bound (37.3). default Score unchanged; config hash 91c76e41246d unchanged'
lane: next
verified: U
evidence: 'nice -n 19 go test -p 1 ./internal/gearscore/... (TestDerivedManaAgreement, TestDerivedManaTwoClasses, TestManaUnitAnchor); go vet and GOOS=windows go vet ./internal/gearscore; go run ./cmd/effcfg --app --check hash 91c76e41246d unchanged'
owns:
  - "internal/gearscore/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
OWNER DECISION 2026-12-23 (popup): derived gear scores must MATCH SoloLeveling first (target ~90% agreement per shipped sololeveling_* build on a fixed item-pair corpus), and may diverge only where earned runs show ours does better. Why: replace mana 0.5, energy, mana recovery 2.2 and the mana_heavy flag by pool and regen against ManaPerSec of the main attack (internal/power/skilldamage.go:274): a term only while the attack cannot be sustained. Study section 3. Size S.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Mana terms derived from the main attack's mana per second; no mana_heavy flag read
- [x] #2 Two builds of different classes tested (one mana-hungry, one not); agreement per sololeveling_* build reported
<!-- AC:END -->
