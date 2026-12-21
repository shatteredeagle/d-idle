---
id: TASK-816
title: 'sellall: Vault Sell all button, two-tap confirm, scope all_sellable'
status: Verify
assignee:
  - credit-runner
created_date: '2026-11-22T19:39:00Z'
labels:
  - watch
  - feature
  - lane-bot
milestone: m-15
dependencies: []
priority: medium
ordinal: 372000
card: "sellall"
owns:
  - "internal/vaultkeep"
  - "internal/watch"
  - "cmd/d2bot/vaultkeep.go"
  - "docs/vault.md"
  - "docs/ui/vault-sell-all"
  - "tools/provingground/scenarios/vaultsellall.json"
  - "tools/uishots"
  - "tools/uishots.sh"
exclusive: []
contracts: []
lane: later
result: "Remaining (live): AC 2 scenario vault.sell-all GREEN on a lab slot. closecards3: status set to Done, merged on main; only the live or lab boxes above remain open (listed in Remaining). Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: Scenario vault.sell-all GREEN on a lab slot (live check, not run by the worker). Backlog cleanup 2026-12-20 (bclean-verify1): stays Verify, the only open item is the live check named in live_check."
live_check: "Proving Ground row on a lab slot (tools/live.sh d2scenario -id <row>, scenario file tools/provingground/scenarios/vaultsellall.json), seeds Paladin 11 and Sorceress 3; success = GREEN 3 of 3 with writes after start 0 (setups are CHEATED, so mechanics only) row vault.sell-all; success = two-tap confirm credits the sale gold at once"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Sell all (N) button, two-tap in-place confirm, scope all_sellable listed by the bot, idempotent order id, tests, docs, screenshots
- [ ] #2 Scenario vault.sell-all GREEN on a lab slot (live check, not run by the worker)
<!-- AC:END -->
