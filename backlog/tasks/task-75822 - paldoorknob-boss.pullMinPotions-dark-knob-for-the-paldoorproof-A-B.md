---
id: TASK-75822
title: 'paldoorknob: boss.pullMinPotions dark knob for the paldoorproof A/B'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-25T21:29:00Z'
updated_date: '2026-12-26T09:05:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: medium
ordinal: 69384000
card: "paldoorknob"
no_milestone: "one-off lab A/B knob for card paldoorproof"
branch: agent/paldoorknob
lane: next
ship: dark
verify: live
verified: offline
result: "merged-ready offline, not verified live: dark knob boss.pullMinPotions (default 0 = row value) for pullMinPotionsTunable rows (Paladin Andariel); CFG-hash-moving"
live_check: "paldoorproof pair on seeds 6741-6746: control boss.pullMinPotions=6, treatment default"
started: 2026-12-25
owns:
  - "internal/boss/encounter.go"
  - "internal/boss/encounters.json"
  - "internal/boss/run.go"
  - "internal/boss/encclass_test.go"
  - "internal/env/tuning_boss.go"
  - "cmd/d2bot/boss.go"
  - "data/darklaunch/boss.pullMinPotions.json"
  - "release/gates.json"
exclusive: []
contracts: []
knob:
  - "boss.pullMinPotions"
evidence: go test -short -p 1 ./internal/boss ./internal/env ok; go vet boss env d2bot; knobdump -write; darklaunch check ok
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Dark knob so control and treatment arms run on one main pin. CFG-hash-moving. Done when merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 boss.pullMinPotions knob (default 0 = row value) replaces pullMinPotions of rows marked pullMinPotionsTunable only
- [x] #2 tested on Paladin and Necromancer rows
- [ ] #3 Live check: paldoorproof pair on seeds 6741-6746: control boss.pullMinPotions=6, treatment default (live check)
<!-- AC:END -->
