---
id: TASK-1817
title: 'palgatefix: Paladin Andariel act gate clvl 18 (T18 kit, merc on, retreat on)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T16:49:00Z'
labels:
  - bot
  - bot-fix
  - unverified-live
  - lane-bot
dependencies: []
priority: medium
ordinal: 1807000
card: "palgatefix"
no_milestone: "owner decision 2026-12-05"
branch: agent/palgatefix
lane: next
verify: live
controls: "Sorceress row unchanged at 18; melee archetype (barbarian, amazon, assassin, druid) unchanged at 15/14; necromancer row untouched; the game's own boss floor (boss_levels.go) untouched"
live_check: "Earned Paladin andyrecert row level.fresh-andariel-b-recert, a registered seed, shipping engine pin; success: log line 'act gate met: the board may start the boss' appears at clvl 18 with the T18 kit and merc, the Andariel fight starts, and the gate does not hold the hero below 18; read the G1 line of andyrecert.py report (GATE G1 MET or PARTIAL)"
owns:
  - "internal/plandata/actgates.json"
  - "internal/plandata/actgates_test.go"
  - "docs/questboard.md"
  - "docs/research/realtime-pacing-2026-12-04.md"
exclusive: []
contracts: []
result: "moot: gate stays at clvl 18, G1 judges (owner decision 2026-12-28, drift triage Q1). Earlier result: Paladin Andariel gate 18/18; arena evidence only, not verified live."
evidence: "owner decision 2026-12-28, drift triage Q1 (docs/research/drift-live-owner-triage-2026-12-28.md); earlier evidence kept in the card history"
verified: U
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner decision 2026-12-05: the Paladin gate moves from clvl 15/14 to 18 on the arena evidence in the card's evidence line. Done when: actgates.json Paladin row is 18/18, tests encode it, the pacing doc and questboard doc say so.
<!-- SECTION:DESCRIPTION:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).

Verify batch 2026-12-24 (verifybatch1, tip 8c98abb7e5): P2 Paladin 6210 (Earned, writes 0): 'act gate met: the board may start the boss' appears 5 times (first 2026-12-23T02:55:27) and S2 74, but the board's recommended level is now 11 (margin-wall lines say 'N levels under the recommended 11'), not clvl 18 with T18 kit as the card expects, and no G1 report line was read; doubtful, stays Verify
