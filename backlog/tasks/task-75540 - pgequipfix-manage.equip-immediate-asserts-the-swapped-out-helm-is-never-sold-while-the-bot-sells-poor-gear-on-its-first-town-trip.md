---
id: TASK-75540
title: 'pgequipfix: manage.equip-immediate asserts the swapped-out helm is never sold while the bot sells poor gear on its first town trip'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T11:44:00Z'
labels:
  - bot
  - bug
  - lane-ops
dependencies: []
priority: medium
ordinal: 69293000
card: "pgequipfix"
no_milestone: "scenario hygiene found in the rebase PG A comparison"
branch: agent/pgequipfix
lane: next
verified: U
owns:
  - "tools/provingground/scenarios/manage.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Found 2026-12-23 (docs/probes/fork-rebase-20261221-switch.md, PG A): manage.equip-immediate (Paladin 11) is GREEN or RED on the SAME binary. The equip always works (player equip Cap -> head done). The bot then drops to ~20 percent life and takes a town trip; when the sell step runs it logs 'sell: sold' (rule g-poor-gear, shadow lines 'sell Cap today=sell') and the swapped-out cap leaves the pack: item_in_pack cap where pack min 1 fails. When the repair/shop chores fail first (panels still open) nothing is sold: GREEN. Runs: current tier 02:10 GREEN, same binary solo 06:3x RED, rebase tier RED, old rebase binary solo RED. The log_line regex /(drop|trash|sold|sell).*cap/ does not match 'sell: sold'. Done when the verdict does not depend on the bot's sell step.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 verdict no longer depends on whether the bot's first town visit sells the cap: pin the cap as keep for this scenario, or assert the equip itself, or end the check before the first town trip
- [ ] #2 log_line assert regex matches the real line 'sell: sold' or is removed
<!-- AC:END -->
