---
id: TASK-2024
title: 'antidotestack: antidote drink on poison in ordinary Normal combat, and a probe of stacked antidote duration'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-05T18:00:00Z'
labels:
  - bot
  - probe
  - lane-bot
  - parked
milestone: m-21
dependencies: []
priority: medium
ordinal: 2024000
card: "antidotestack"
branch: agent/bossdrink2
lane: parked
evidence: docs/research/priorart/kolbot-ecosystem-deep-read-2026-12-05.md
verified: U
partial: true
partial_reason: "the live state-timer probe on a hero (box 1) was not run; stacking is read from the fork and the trace docs"
result: "stacking read from the fork (duration adds 30 s per drink, resist +50 does not stack, each drink cures poison); Normal reactive drink behind dark knob combat.antidoteNormal (default 0); arena arms 0/1/2/6 pre-pull antidotes at Paladin 16: kills 1/2/2/2 of 8, no gain, no change adopted. The live state-timer probe was not run. Not verified live. Cleanup 2026-12-20: Deferred, not closed: the knob is off and the probe box 1 never ran."
lane_note: "dark knob combat.antidoteNormal (default 0) and the throwaway-hero state-timer probe (box 1) were not run; unfreeze when an earned Paladin run dies to poison in Normal (d2why -attempts cause) or the owner asks for the stacking probe"
owns:
  - "internal/combat/hard.go"
  - "internal/resource/hell.go"
  - "internal/boss/preantidote_test.go"
  - "internal/resource/hell_test.go"
  - "internal/env/tuning_combat.go"
  - "cmd/d2scenario/bossarena.go"
  - "data/darklaunch/combat.antidoteNormal.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Andariel is the poison boss and the clips lost 40 to 100 life to poison before the pull; ordinary combat drinks no antidote in Normal (hard.go:84-87) and SoloPlay drinks a dozen at once before her (core/Town.js:1295-1306). Done when: the Normal reactive drink exists behind a test and the stacking probe states yes or no.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 probe on a throwaway hero: three antidotes in a row, read the state timer and poison resist twice, record the ledger line
- [x] #2 mem.Fake poisoned Normal hero drinks once per duration; the Hell test is unchanged
<!-- AC:END -->
