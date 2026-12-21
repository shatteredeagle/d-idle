---
id: TASK-74781
title: 'herostatapi: the hero reply carries stamina, attack rating and the second damage row'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T03:19:00Z'
labels:
  - watch
  - feature
  - lane-api
milestone: m-19
dependencies:
  - TASK-74780
priority: medium
ordinal: 68942000
card: "herostatapi"
branch: agent/herostatapi
verified: live
result: "merged; /api/hero serves stamina, maxStamina, attackRating (omitempty), seen live through the UI by herostatui (TASK-74782: Stamina 89/89 and Attack Rating 260 on the lab Mac, level-1 Paladin). damage2 is not served (U, empty). AC 2: ui/test/fixtures/hero.json carries the three fields and wirecheck is green (bclean-todo1 2026-12-20: 14 pinned, 0 UNPINNED). Closed by bclean-todo1 2026-12-20."
evidence: "go test -p 1 ./internal/watch (card); python3 -I ui/tools/wirecheck.py -> 14 pinned, 0 UNPINNED, 0 known gaps, 0 bad paths; TASK-74782 result"
owns:
  - "internal/watch/hero.go"
  - "internal/watch/herosheet_test.go"
  - "internal/watch/contract_test.go"
  - "internal/watch/testdata/contract/hero-paladin.shape"
  - "internal/watch/testdata/contract/hero-sorceress.shape"
  - "docs/watch-api.md"
exclusive: []
contracts:
  - "docs/watch-api.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Second link of the Hero empty-boxes chain (bot TASK-74780 first, ui card after). The ui lane needs: GET /api/hero, under stats: stamina {cur,max} ints, attackRating int, damage2 {min,max} (or the names the bot card finds); each absent when not read, never zero. Adjust names to the bot result.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 GET /api/hero adds optional fields stamina, maxStamina, attackRating (second damage row not served, U); documented in docs/watch-api.md, shape goldens updated
- [x] #2 python3 -I ui/tools/wirecheck.py stays green with the new paths pinned; fixture ui/test/fixtures/hero.json carries them
<!-- AC:END -->
