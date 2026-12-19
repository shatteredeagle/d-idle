---
id: TASK-75149
title: 'retrycaplab: lab-only override of the quest board''s boss retry cap (product default unchanged)'
status: Proposed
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
partial: true
partial_reason: "the knob key itself (internal/env tuning_*.go, docs/knobs.md generated, data/darklaunch/<knob>.json, internal/bot/actgate.go autoInput) is outside owns; only the questboard side (AutoInput.NoRetryCap) is done"
result: "merged, not verified live. questboard side done: AutoInput.NoRetryCap lifts the AutoRetry.Max cap in retryWhy and the boss_failed event; level/torso/merc change rule still applies; default false = product contract unchanged. Two-build tests in auto_test.go. Still needed: knob route-style entry (proposed key quests.autoRetryNoCap, [dark-launch], default 0) in internal/env, row data/darklaunch/quests.autoRetryNoCap.json, and actgate.go autoInput setting in.NoRetryCap from it. Night line (not changed): tools/night defaults (ops repo, absent here) should add quests.autoRetryNoCap=1 for lab arms."
evidence: "go vet ./internal/questboard; go test -p 1 -count=1 ./internal/questboard (TestReadyBossRetryCapOverride, TestRetryWhyNoRetryCap)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner 2026-12-19: 'Lab only override'. internal/questboard/auto.go retryWhy: after AutoRetry.Max attempts the board stops (boss_failed: N attempts by itself are spent; it waits for you). That is the away/pact product contract and stays the default. Lab arms must keep trying until the kill or the run budget. Note: in RG6186 the 3 counted attempts never reached the boss (clvl-19/20 town stall, card brokedead); this knob does not fix that. Knob rules: docs/process/dark-launch.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 a knob, default off and described with [dark-launch] (its row data/darklaunch/<knob>.json in the same change), that makes retryWhy ignore AutoRetry.Max for lab arms while keeping the level, body-armour and merc change condition between attempts; the product default is unchanged
- [x] #2 tests on two builds (Paladin and Sorceress): cap applies with the knob off, retries continue past Max with it on
- [x] #3 a night config line to turn it on for lab arms (tools/night defaults) is named in the result, not changed here
<!-- AC:END -->
