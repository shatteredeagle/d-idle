---
id: TASK-1253
title: 'dark-bot.arbiterControl: dark-launch knob bot.arbiterControl (ledger mirror)'
status: Dark
assignee:
  - credit-runner
created_date: '2026-11-29T17:32:46Z'
labels:
  - bot
  - feature
  - lane-ops
  - dark
milestone: m-13
dependencies: []
priority: medium
card: "dark-bot.arbiterControl"
mirror: darklaunch
knob:
  - "bot.arbiterControl"
owns:
  - "data/darklaunch/bot.arbiterControl.json"
exclusive: []
contracts: []
lane: next
lane_note: "backlog cleanup 2026-12-20: ledger row bot.arbiterControl is enabled (code default 0, on in a sandbox or the app preset). review_by 2026-12-17 is past; enabled rows do not fail the ledger check (only dark and trial do), but the date is stale. Recommendation (coordinator, owner of the row): extend with a dated reason or retire; graduation needs the per-family replay verdicts plus a 24 h sandbox watch and an owner go per family (enable_criteria)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Mirror of data/darklaunch/bot.arbiterControl.json, kept by tools/backlog/darkcards.py sync: edit the ledger, not this card. Built by: arbmig stage 3 (agent/arbmig3). Why off: Control path built, family list in bot.arbiterFamilies (default survive and player, bits 3). Wired families and their verdicts: survive+player (bits 1,2), chores+claim (bits 4,8; verdicts chores and claim pass offline, arbfam entry 1), goldfarm+recovery (bits 16,32; verdicts pass offline, arbfam entry 2), quest (bit 64; verdict passes offline, arbfam entry 3), level (bit 128; verdict passes offline, arbfam entry 4). Not run live; the outcome verdicts are a model of the monitor (U). Enable criteria: Per family: d2scenario arbiter-replay verdict passes and the incident scenario rows green on a lockstep run, then flip on ONE sandbox with bot.arbiterShadow 1, 24 h invariant-monitor watch with automatic revert on a hard breach (docs/process/dark-launch.md), owner go per family Review by: 2026-12-09.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 the ledger row graduates (default-on, knob deleted) or retires
<!-- AC:END -->
