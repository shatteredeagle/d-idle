---
id: TASK-1204
title: 'tabstore: vault store gains tab positions, move and tab events, unit records, shelf, export v2 and check findings'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-29T04:53:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: medium
ordinal: 568000
card: "tabstore"
lane: now
ship: dark
evidence: go test ./internal/vault -run Tab (replay both directions, torn lines, occupancy property test); vault check findings overlap/outside/stack/unknown-tab; knob loot.vaultTabs flips with a 2 h sandbox window
owns:
  - "internal/vault/"
  - "cmd/d2bot/opscmd.go"
  - "cmd/d2bot/opsvault_test.go"
  - "cmd/d2bot/vaultpage.go"
  - "cmd/d2bot/vaultkeep.go"
  - "internal/env/tuning_loot.go"
  - "docs/knobs.md"
  - "data/darklaunch/loot.vaultTabs.json"
  - "docs/vault.md"
exclusive: []
contracts: []
knob:
  - "loot.vaultTabs"
knob_net: "+1 owner-ok (user 2026-11-28, one dark knob loot.vaultTabs for the tab model, brief of card tabstore)"
result: 
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: L

Card 1 of docs/design/vault-tabs-2026-11-28.md section 14. Interface to card 2 (tabplace) fixed: Tabs(), Occupancy(tab), Place(id, at, ver), Move(moves, ver).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Records carry an optional position (tab, cell or slot, footprint) in the add line; move, tab and tabs events; Tabs, Occupancy, Place, Move exposed for card tabplace
- [ ] #2 Unit records (no dedupe) with tabs on; occupancy index never overlaps (property test); bad position on replay degrades to the shelf with a counted anomaly
- [ ] #3 Old log replays unchanged as the shelf; a new log read by the old reader semantic loses no live record it could see; torn and crash cases
- [ ] #4 Export v2 with tabs and positions; import v1 and v2
- [ ] #5 d2bot ops vault check reports overlap, outside, stack, unknown-tab, idclash
- [ ] #6 Knob loot.vaultTabs default 0 with [dark-launch], ledger row with a 2 h flip_plan; docs/knobs.md regenerated
<!-- AC:END -->
