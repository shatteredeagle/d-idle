---
id: TASK-1447
title: 'sorcmana: mana kit floor fits the hero''s pool (F3)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T07:51:00Z'
updated_date: '2026-12-01T08:20:00Z'
labels:
  - bot
  - bot-fix
  - dark
  - merged-not-verified
dependencies: []
priority: medium
ordinal: 677000
card: "sorcmana"
no_milestone: "follow-up of sorcstall"
branch: agent/sorcmana
lane: next
ship: dark
owns:
  - "internal/task/"
  - "internal/env/"
  - "internal/d2/classtraits.go"
  - "internal/d2/classtraits.json"
  - "internal/bot/routeguard.go"
  - "data/darklaunch/route.manaKitFit.json"
  - "docs/knobs.md"
  - "backlog/tasks/task-1448 - dark-route.manaKitFit-ledger-mirror.md"
exclusive: []
contracts: []
result: "Offline only, NOT verified live. go test -p 1 ./internal/task ../env ../d2 green incl. TestManaKitFitsThePool (Sorceress 65/100 mana, Necromancer, Druid unchanged). Ships dark: route.manaKitFit default 0. Build-specific data: internal/d2/classtraits.json manaKitBarPct (Sorceress 40, others 0 = flat)."
knob:
  - "route.manaKitFit"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: the flat `2 mana potions` road guard fired 444 times for a 65 mana Sorceress (docs/research/sorceress-stall-clvl16-2026-12-01.md F3). Done when: with knob route.manaKitFit on, the floor is potions worth classtraits manaKitBarPct of max mana (Sorceress 40, potion 30 mana U), min 1, max the flat count; other classes unchanged; the knob is dark (fast-lane item 5, kit gate).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 mana floor scales with max mana via class trait, Sorceress and a second class tested
- [x] #2 knob route.manaKitFit ledger row, default 0
- [x] #3 checks pass (offline only, not verified live)
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
