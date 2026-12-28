---
id: TASK-76006
title: 'andyquest: move the auto_quests unlock rung to Andariel on Normal (ADR 0040)'
status: Done
assignee:
  - live-agent
created_date: '2026-12-27T20:59:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: high
ordinal: 69448000
card: "andyquest"
no_milestone: "owner order 2026-12-27 player-facing ready queue"
branch: agent/andyquest
lane: next
verified: U
result: "auto_quests feat boss_killed baal -> andariel on Normal (data/unlocks/automations.json); 6 test files move to the Andariel word, Baal-only synthetic saves now leave quests locked; docs and features.json text updated; config hash 54e671621ef6 -> 14eabefdc04d (CFG ALONE, after playcap30); release/gates.json diff is exactly config_hash 54e671621ef6 -> 14eabefdc04d (coordinator-approved one-line pin); CFG cards ahead of it: playcap30 (does not move the hash); lane-lab G1 verdict STAYS VALID: scenario row effcfg hashes identical before/after (Sorceress 0140026caf78, Barbarian 8db422820677, Paladin 0f60cad55c76; Amazon, Assassin, Druid, Necromancer not measured, same path), only the --app hash moves; merged, not verified live"
evidence: "go test -count=1 -p 1 ./internal/automation ./cmd/d2bot ./internal/watch ./tools/uishots: ok"
owns:
  - "data/unlocks/automations.json"
  - "docs/automation-unlocks.md"
  - "release/features.json"
  - "release/gates.json"
  - "internal/automation/automation_test.go"
  - "internal/automation/merc_test.go"
  - "internal/automation/order_test.go"
  - "cmd/d2bot/automation_test.go"
  - "cmd/d2bot/automation_dash_test.go"
  - "cmd/d2bot/automation_baal_synth_test.go"
exclusive: []
contracts: []
updated_date: '2026-12-28 02:09'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner accepted ADR 0040: quest auto-start unlocks at the Andariel kill on Normal (account scope: the same feat on 3 heroes). Data only, no Go literal. Player outcome: a player who kills Andariel stops tapping Start for every quest. MERGE AFTER THE 0.1.11 CUT (touches the window or data inputs of the release). Source: coordinator audit and ready-queue draft 2026-12-27 (player-facing work was about 3% of open cards).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 data/unlocks/automations.json row auto_quests uses Andariel on Normal; docs/automation-unlocks.md and release/features.json text match; tests pass
<!-- AC:END -->
