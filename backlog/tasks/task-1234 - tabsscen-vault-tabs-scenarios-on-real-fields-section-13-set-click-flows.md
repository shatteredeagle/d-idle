---
id: TASK-1234
title: 'tabsscen: vault tabs scenarios on real fields, section 13 set, click flows'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T12:40:00Z'
updated_date: '2026-11-29T16:51:00Z'
labels:
  - watch
  - feature
milestone: m-5
dependencies: []
priority: medium
parent_task_id: TASK-1333
ordinal: 582000
card: "tabsscen"
lane: next
ship: on
evidence: "offline: internal/scenario TestVaultTabsScenario* replays the api scripts against the real watch handlers and vault store; live runs stay pending"
owns:
  - "tools/provingground/scenarios/vaulttabs.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/"
  - "internal/scenario/"
  - "tools/uishots/"
  - "tools/uishots.sh"
  - "cmd/d2scenario/tap.go"
  - "cmd/d2scenario/tablisten_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: card 18 of the vault tabs build wrote five PENDING scenarios whose assertion paths were guesses. Done when: every path reads a real field (proved offline against the real handlers), the section 13 set exists, the click flows exist, and the scenarios that need a hidden lab slot stay pending with an exact reason.

result: All ten scenarios of vaulttabs.json read real fields (replayed offline: TestVaultTabsScenarioPathsAreRealFields, TestVaultTabsMoveScenarioReplaysOffline run the vault.tabs-move api script against the real watch handler and store and pass its assertions). Added vault.tabs-affinity, vault.gemtab-cap, vault.shop-buy, vault.shop-reserve, cube.gems-from-tab (loot.filter-reveal is the nowhere scenario). Runner: journal words moved, missed <reason>, tab <reason>; trigger.api listener "view" (GET routes such as /api/vault/shop whose `locked` is the reveal state); {{vault.ver}} template. uishots: fixtures tabs, tabs-shelf, tabs-full and --vt flows tabs*, ran one flow headless on the worker host (item moved from the Old vault into Main, picture checked). NOT run live: all scenarios stay pending (they need a hidden lab slot; five also need a tab layout seed and two a reveal seed that the runner lacks, named in each pending_reason).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 assertion paths of the five scenarios read real fields of GET /api/vault, the shop and cube replies
- [x] #2 section 13 scenarios added (affinity chain, gem cap, shop buy, cube gems)
- [x] #3 offline test replays tabs-move and checks every path against real replies
- [x] #4 uishots tabs fixture and --vt click flows added
- [x] #5 live scenarios stay pending with exact pending_reason
<!-- AC:END -->
