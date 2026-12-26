---
id: TASK-75351
title: 'manasupply: caster spare mana in the pack, kit gate counts pack mana'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-22T13:54:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 69211000
card: "manasupply"
no_milestone: "worker card"
branch: agent/manasupply
lane: parked
lane_note: "owner 2026-12-26 (popup): outcome not measured: reopen when a recipe night or door bench measures its metric (live_check) within the ten-card outcome cap"
verify: live
verified: U
result: "merged, not verified live: the kit gate counts pack mana and Sorceress/Necromancer/Druid carry 4-6 spare mana in the pack (data rows); offline tests only, live arm open"
evidence: "go test -p 1 ./internal/d2 ./internal/bot ./internal/town/...; TestKitCountsPackMana, TestPackBufferFor"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "fresh sololeveling_sorceress_start arm, zero writes after start: kit trips per game hour and out-of-mana back-offs vs the SXO3010 baseline (342 trips in 60 game h)"
owns:
  - "internal/bot/kitgate.go"
  - "internal/bot/kitmana_test.go"
  - "internal/bot/packbuffer_test.go"
  - "internal/d2/classtraits.json"
  - "internal/d2/classtraits_test.go"
  - "docs/probes/mana-supply-2026-12-22.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner: fix the potion/mana supply first. Why: docs/probes/mana-supply-2026-12-22.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 kit gate counts pack mana (two builds tested)
- [x] #2 caster rows carry spare mana (data), tests green
- [ ] #3 Live check: fresh sololeveling_sorceress_start arm, zero writes after start: kit trips per game hour and out-of-mana back-offs vs the SXO3010 baseline (342 trips in 60 game h) (live check)
<!-- AC:END -->
