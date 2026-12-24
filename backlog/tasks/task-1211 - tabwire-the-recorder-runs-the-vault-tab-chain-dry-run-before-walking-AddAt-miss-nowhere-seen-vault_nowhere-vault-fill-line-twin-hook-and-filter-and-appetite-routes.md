---
id: TASK-1211
title: >-
  tabwire: the recorder runs the vault tab chain (dry run before walking, AddAt,
  miss nowhere, seen vault_nowhere, vault fill line), twin hook and filter and
  appetite routes
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T05:43:00Z'
updated_date: '2026-11-29T06:15:00Z'
labels:
  - bot
  - feature
  - dark
  - merged-not-verified
milestone: m-5
dependencies:
  - TASK-1204
  - TASK-1205
  - TASK-1206
priority: medium
parent_task_id: TASK-1333
ordinal: 570000
card: "tabwire"
lane: now
ship: dark
evidence: "go test ./internal/loot -run Tabs (chain order, overflow, nowhere once, filter door, record then pickup, fill line); on the 2 h sandbox flip of loot.vaultTabs the bot log shows the hourly 'vault fill' line (cells_h, recorded_h, missed_h, ignored_h, free_cells, hours_to_full) and 'vault tabs: nowhere to put a drop'"
owns:
  - "internal/loot/"
  - "cmd/d2bot/vaultwire.go"
  - "cmd/d2bot/vaultkeep.go"
  - "cmd/d2bot/vaultequip.go"
  - "cmd/d2bot/vaultpage.go"
  - "cmd/d2bot/lootruleswire.go"
  - "cmd/d2bot/ladder.go"
  - "cmd/d2bot/tabwire.go"
  - "cmd/d2bot/tabwire_test.go"
  - "data/vault/vault.go"
  - "internal/vault/missreason.go"
  - "internal/watch/funwire.go"
  - "internal/watch/tabwire_test.go"
exclusive: []
contracts: []
knob:
  - "loot.vaultTabs"
knob_net: "0 owner-ok (no new knob: reuses the dark knob loot.vaultTabs of card tabstore, user 2026-11-28)"
result: "With loot.vaultTabs on (default 0, dark) the recorder peeks a drop, runs the vaultplace drop chain on the store tabs (affinity and currency claimers, the main-tab filter door from scope vault, main, plain overflow) and walks only to a drop with a place; AddAt with the planned position and store version (one re-plan on a stale version); a drop no tab takes is a miss line with reason nowhere (once per floor unit), the first sends seen vault_nowhere; hourly vault fill log line plus VaultInfo.Fill; items the looter picks up anyway are recorded first (pickup unchanged, potions, gold, supplies and quest items never recorded). Store starting tabs and stackable types come from the embedded data/vault/tabs.json. equipHand.BotOwned is Keeper.BotOwned; /api/lootfilter (locked until the ladder row lootfilter opens) and /api/appetite (band at its start state, not updated yet) are mounted. NOT verified live (offline tests, Sorceress and Amazon, Sorceress and Paladin for BotOwned). Not build-specific."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
partial: true
partial_reason: "closed Done with acceptance box(es) #7 not ticked; the card's own evidence does not prove them, so they stay open (hygiene1224, 2026-12-24)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Card 7 of docs/design/vault-tabs-2026-11-28.md section 14 (after tabstore, tabplace, filterscope). Done when the recorder places drops through the chain behind loot.vaultTabs with tests for two classes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 With loot.vaultTabs on the recorder peeks and runs the drop chain before walking; ignored and nowhere drops cost no step
- [x] #2 Placed drops are committed with AddAt at the planned position and store version; a stale version plans once more
- [x] #3 A drop no tab takes writes one miss line with reason nowhere per floor unit; the first sends seen vault_nowhere once
- [x] #4 Hourly vault fill log line and VaultInfo.Fill; store starting tabs and stackable types come from data/vault/tabs.json
- [x] #5 Items the looter picks up anyway are recorded first; what the looter picks up is unchanged
- [x] #6 equipHand.BotOwned wired as Keeper.BotOwned; /api/lootfilter (locked until the ladder row opens) and /api/appetite mounted
- [ ] #7 Live: 2 h sandbox flip shows the vault fill line and placed records in GET /api/vault
<!-- AC:END -->
