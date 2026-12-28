---
id: TASK-76044
title: 'ladderkinds: automation row kinds, prices and tree-layout keys (ADR 0046)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-28T02:26:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-22
dependencies: []
priority: medium
ordinal: 69463000
card: "ladderkinds"
serves: "player:unlock ladder"
branch: agent/ladderkinds
lane: next
verified: U
result: "Rows carry kind (grant|buy), branch, pos {col,row}, prereq [ids] and prices; the four rows are authored (quests, merc, equip grant; vault tidy buy opened by Andariel Normal, was the Baal Normal stand-in) plus 7 planned deferred buy rows (no knob, never unlocked); schema and layout in docs/automation-unlocks.md. Engine: Parse validates kinds, prices, branches, edges (no cycle, no stranger) and cells; Status gains kind, branch, open; a buy row is on only when Gate.Bought says so (the spenders are card ladderspend; until then vault tidy auto stays OFF for everyone except DIDLE_DEV, the Vault Tidy button is unaffected). CFG: app config hash 14eabefdc04d -> c2b1ba0fd83f (only the vault tidy unlock_text moved it; kind, pos, prereq and prices are not in the hash), pinned in release/gates.json in this branch, CFG alone, lane-lab G1 verdict (49c5e22017 vs parent 48ed8ff358): STAYS VALID for the rows measured, effcfg --scenario unchanged: Sorceress level.fresh-andariel-sorc-b 0140026caf78, Barbarian level.fresh-andariel-bar-b 8db422820677, Paladin level.fresh-andariel-b-recert 0f60cad55c76; Amazon, Assassin, Druid, Necromancer not measured (same path, U). CFG cards ahead: none known. OWNER PRICE PLACEHOLDERS (gold per hero / Ether per account): auto_vault_tidy 10000/10, route_picker 25000/25, merc_swap 25000/25, auto_cube 40000/40, route_rotations 60000/60, auto_gamble 100000/100, auto_imbue 150000/150, auto_runewords 150000/150; the difficulty step grant row is not authored (ADR round 8 names no feat file for it). Not verified live."
evidence: "go test -count=1 -p 1 ./internal/automation ./cmd/d2bot ./tools/uishots ./internal/effcfg ./internal/watch ok; go run ./cmd/effcfg --app --check holds (config c2b1ba0fd83f); git diff origin/main -- release/gates.json is the one config_hash line"
owns:
  - "data/unlocks/automations.json"
  - "internal/automation"
  - "docs/automation-unlocks.md"
  - "release/gates.json"
  - "release/features.json"
  - "cmd/d2bot/automation_baal_synth_test.go"
  - "tools/uishots/fixtures_actions.go"
exclusive: []
contracts: []
updated_date: '2026-12-28 02:47'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
ADR 0046 rounds 2c, 4, 7, 8. CFG card: moves the app hash. Prices are owner decisions (parked in the ADR).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 automations.json: per row kind (grant|buy), price fields, branch (automation|cap|view), layout pos {col,row} and prereq [ids]; schema documented for lane-api and lane-ui
- [x] #2 the four rows: quest auto-start grant at Andariel Normal, merc care grant at Andariel Normal, auto-equip grant at Baal Nightmare, vault tidy buy opened by Andariel; deferred buy rows per ADR 0046 round 8
- [x] #3 every buy price is a marked placeholder, listed in the card result for the owner
- [x] #4 config_hash re-pinned in release/gates.json in the same branch; lane-lab impact verdict before merge (CFG alone)
<!-- AC:END -->
