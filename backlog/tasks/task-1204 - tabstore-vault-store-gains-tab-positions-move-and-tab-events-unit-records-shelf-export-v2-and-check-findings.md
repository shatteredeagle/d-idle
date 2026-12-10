---
id: TASK-1204
title: >-
  tabstore: vault store gains tab positions, move and tab events, unit records,
  shelf, export v2 and check findings
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T04:53:00Z'
updated_date: '2026-11-29T05:45:00Z'
labels:
  - bot
  - feature
  - dark
milestone: m-5
dependencies: []
priority: medium
parent_task_id: TASK-1333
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
result: "Vault store gains tabs behind loot.vaultTabs (default 0, dark): optional record positions (grid cell plus footprint, or currency slot), move/tab/tabs log events, unit records instead of dedupe, an occupancy index, the Old vault shelf for unplaced records, snapshot v2, export v2 and new vault check findings; the store API the placer needs (Tabs, Occupancy, Place, Move, AddAt) is in and tested against the merged internal/vaultplace. NOT verified live (offline tests only: replay both ways, torn lines, bad positions, 40-seed occupancy property). Rollback: an older binary reads the log, sees one record per live content, skips the new events. Graduation: 2 h sandbox flip once the tabwire/tabapi scenarios are green, then default 1 and the knob deleted. Not build-specific (no class data)."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: L

Card 1 of docs/design/vault-tabs-2026-11-28.md section 14. Interface to card 2 (tabplace) fixed: Tabs(), Occupancy(tab), Place(id, at, ver), Move(moves, ver).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Records carry an optional position (tab, cell or slot, footprint) in the add line; move, tab and tabs events; Tabs, Occupancy, Place, Move exposed for card tabplace
- [x] #2 Unit records (no dedupe) with tabs on; occupancy index never overlaps (property test); bad position on replay degrades to the shelf with a counted anomaly
- [x] #3 Old log replays unchanged as the shelf; a new log read by the old reader semantic loses no live record it could see; torn and crash cases
- [x] #4 Export v2 with tabs and positions; import v1 and v2
- [x] #5 d2bot ops vault check reports overlap, outside, stack, unknown-tab, idclash
- [x] #6 Knob loot.vaultTabs default 0 with [dark-launch], ledger row with a 2 h flip_plan; docs/knobs.md regenerated
<!-- AC:END -->
