---
id: TASK-1268
title: 'dark-loot.vaultTabs: dark-launch knob loot.vaultTabs (ledger mirror)'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T17:32:46Z'
labels:
  - bot
  - feature
  - lane-ops
milestone: m-13
dependencies: []
priority: medium
card: "dark-loot.vaultTabs"
mirror: darklaunch
knob:
  - "loot.vaultTabs"
owns:
  - "data/darklaunch/loot.vaultTabs.json"
exclusive: []
contracts: []
result: "ledger row default-on (data/darklaunch/loot.vaultTabs.json): graduated 2026-12-05, knob deleted (card vaultgrad); scenarios vault.tabs-place, vault.tabs-nowhere, loot.filter-reveal green on the Mac lab. Status synced by tools/backlog/darkcards.py sync in backlog cleanup 2026-12-20 (bclean-deferred-dark)."
evidence: "commit 2a70459a0d (vaultgrad); docs/probes/vault-tabs-graduation-runs-2026-12-05.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Mirror of data/darklaunch/loot.vaultTabs.json, kept by tools/backlog/darkcards.py sync: edit the ledger, not this card. Built by: tabstore (TASK-1204). Why off: Vault store schema change (tab positions, unit records, move/tab/tabs events): fast-lane ship-dark list (vault store mutation). The placer (tabplace), recorder wiring (tabwire), API (tabapi) and page (tabui) follow the same knob. Enable criteria: go test ./internal/vault green (replay both directions, torn lines, occupancy property test), then scenarios vault.tabs-place and vault.tabs-nowhere green once cards tabwire and tabapi land; no hard invariant breach in the 2 h window and `d2bot ops vault check` clean on the sandbox vault after it Review by: 2026-12-01.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the ledger row graduates (default-on, knob deleted) or retires
<!-- AC:END -->
