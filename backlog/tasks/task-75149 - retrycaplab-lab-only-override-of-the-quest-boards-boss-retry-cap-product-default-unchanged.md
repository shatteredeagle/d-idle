---
id: TASK-75149
title: >-
  retrycaplab: lab-only override of the quest board's boss retry cap (product
  default unchanged)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-19T19:05:00Z'
updated_date: '2026-12-20T01:25:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
  - merged-not-verified
milestone: m-21
dependencies: []
priority: medium
ordinal: 69074000
card: "retrycaplab"
branch: agent/retrycaplab
lane: next
verified: live
owns:
  - "internal/questboard/auto.go"
  - "internal/questboard/auto_test.go"
  - "internal/env/tuning_quests.go"
  - "docs/knobs.md"
  - "data/darklaunch/quests.autoRetryNoCap.json"
  - "internal/bot/actgate.go"
  - "internal/bot/questboard_test.go"
  - "release/gates.json"
exclusive: []
contracts: []
result: "Closed 2026-12-20 (cleanup TASK-75229): lab-only no-cap retry works live: arms with knob quests.autoRetryNoCap=1 in ARM.txt show Andariel boss-run lines well past the product cap of 3 (RK6172C 94, RK6175C 103, RN6181 59, RN6179 42, RK6174C 30; scan of the \"boss run\" lines). Product default unchanged. The lab night default line is the ops repo. Original result: merged, not verified live; night line to add in ops repo lab-arm defaults: quests.autoRetryNoCap=1"
evidence: "go vet ./internal/questboard; go test -p 1 -count=1 ./internal/questboard (TestReadyBossRetryCapOverride, TestRetryWhyNoRetryCap); cleanup 2026-12-20: arms RK6172C, RK6175C, RN6181 (ARM.txt knobs quests.autoRetryNoCap=1); merge 5baf78712f (agent/retrycaplab)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner 2026-12-19: 'Lab only override'. internal/questboard/auto.go retryWhy: after AutoRetry.Max attempts the board stops (boss_failed: N attempts by itself are spent; it waits for you). That is the away/pact product contract and stays the default. Lab arms must keep trying until the kill or the run budget. Note: in RG6186 the 3 counted attempts never reached the boss (clvl-19/20 town stall, card brokedead); this knob does not fix that. Knob rules: docs/process/dark-launch.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 a knob, default off and described with [dark-launch] (its row data/darklaunch/<knob>.json in the same change), that makes retryWhy ignore AutoRetry.Max for lab arms while keeping the level, body-armour and merc change condition between attempts; the product default is unchanged
- [x] #2 tests on two builds (Paladin and Sorceress): cap applies with the knob off, retries continue past Max with it on
- [x] #3 a night config line to turn it on for lab arms (tools/night defaults) is named in the result, not changed here
<!-- AC:END -->
