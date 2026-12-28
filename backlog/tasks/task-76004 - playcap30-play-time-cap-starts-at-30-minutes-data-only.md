---
id: TASK-76004
title: 'playcap30: play-time cap starts at 30 minutes (data only)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-27T20:52:00Z'
labels:
  - bot
  - chore
  - lane-bot
milestone: m-22
dependencies: []
priority: medium
ordinal: 69447000
card: "playcap30"
branch: agent/playcap30
lane: next
ship: on
evidence: GET /api/playcap minutes 30; go test ./internal/playcap ./internal/watch ./cmd/d2scenario
verified: U
result: "data/playcap/playcap.json 60 -> 30; test and docs updated; effcfg --app hash 54e671621ef6 before and after (playcap data is not in it); merged, not verified live; merge after the 0.1.11 cut"
owns:
  - "data/playcap/playcap.json"
  - "internal/playcap/playcap_test.go"
  - "docs/playcap.md"
  - "docs/questboard.md"
  - "docs/standalone-quickstart.md"
  - "cmd/d2scenario/tap.go"
exclusive: []
contracts: []
updated_date: '2026-12-28 01:33'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner 2026-12-27 (via coordinator): the idle cap starts at 30 min, raised through metaprogression; supersedes 60 (ADR 0036 item 6) and the ADR 0041 tester default. Data only. MERGE AFTER the 0.1.11 cut (release pin takes non-code changes only). effcfg --app hash is 54e671621ef6 before and after (checked).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 data/playcap/playcap.json minutes 30, no Go literal; test and docs quoting 60 updated
- [x] #2 effcfg config_hash impact stated in result
<!-- AC:END -->
