---
id: TASK-75149
title: 'retrycaplab: lab-only override of the quest board''s boss retry cap (product default unchanged)'
status: Queued
assignee:
  - credit-runner
created_date: '2026-12-19T19:05:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-21
dependencies: []
priority: medium
ordinal: 69074000
card: "retrycaplab"
branch: agent/retrycaplab
lane: next
verified: U
owns:
  - "internal/questboard/auto.go"
  - "internal/questboard/auto_test.go"
exclusive: []
contracts: []
updated_date: '2026-12-19 21:15'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner 2026-12-19: 'Lab only override'. internal/questboard/auto.go retryWhy: after AutoRetry.Max attempts the board stops (boss_failed: N attempts by itself are spent; it waits for you). That is the away/pact product contract and stays the default. Lab arms must keep trying until the kill or the run budget. Note: in RG6186 the 3 counted attempts never reached the boss (clvl-19/20 town stall, card brokedead); this knob does not fix that. Knob rules: docs/process/dark-launch.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 a knob, default off and described with [dark-launch] (its row data/darklaunch/<knob>.json in the same change), that makes retryWhy ignore AutoRetry.Max for lab arms while keeping the level, body-armour and merc change condition between attempts; the product default is unchanged
- [ ] #2 tests on two builds (Paladin and Sorceress): cap applies with the knob off, retries continue past Max with it on
- [ ] #3 a night config line to turn it on for lab arms (tools/night defaults) is named in the result, not changed here
<!-- AC:END -->
