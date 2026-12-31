---
id: TASK-25769
title: 'qwait: guard refusals hold the quest instead of giving up'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-09T22:53:00Z'
updated_date: '2026-12-09T23:27:00Z'
labels:
  - bot
  - bug
  - merged-not-verified
  - lane-bot
dependencies: []
priority: high
ordinal: 25631000
card: "qwait"
no_milestone: "owner bug report 2026-12-09"
branch: agent/qwait
lane: next
ship: on
evidence: "journal: no 'quest board: parked ... gave up after 3 tries: refused (route_closed)' for a potion shortage; 'quest board: hold needs_potions' then 'town trip reason=quest guard' | 2026-12-24 verifybatch1, tip 8c98abb7e5: P2 and S2 stored Earned logs: 'quest board: hold needs_potions' present (P2 1, S2 3 e.g. 2026-12-24T11:55:39 1 healing potions < 2) and 0 'gave up after 3 tries: refused (route_closed)'; but the follow-up town trip for the route kit is not shown (gave-up lines in both are no town portal or too weak causes); stays Verify, the trip line is the open part"
verified: U
result: "Walk-hop guard refusals (potions, gold, level, ban) are board holds, not tries; potion holds start a town trip with the route kit. Not verified live (offline unit tests only)."
live_check: "earned andyrecert drain night: bot.log has 'quest board: hold needs_potions' followed by a town trip for the route kit and NO 'gave up after 3 tries: refused (route_closed)' for a potion shortage (observed 'hold needs_potions' in 14 run logs; the follow-up trip line is the open part)"
owns:
  - "internal/bot/boardrefusal.go"
  - "internal/bot/boardrefusal_test.go"
  - "internal/bot/questboard.go"
  - "internal/questboard/desk_reason_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A walk-hop guard refusal a kit, gold, level or ban change lifts is a hold, not one of 3 tries
- [x] #2 A potion shortage hold sends the hero to town with the route kit (guard floor), independent of combat.townPotionMin
- [x] #3 Permanent failures still park after 3; tests green
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.

Backlog cleanup 2026-12-20 (bclean-verify5): stays Verify, lane next. Live check: earned andyrecert drain night: bot.log has 'quest board: hold needs_potions' followed by a town trip for the route kit and NO 'gave up after 3 tries: refused (route_closed)' for a potion shortage (observed 'hold needs_potions' in 14 run logs; the follow-up trip line is the open part)

Verify batch 2026-12-24 (verifybatch1, tip 8c98abb7e5): P2 and S2 stored Earned logs: 'quest board: hold needs_potions' present (P2 1, S2 3 e.g. 2026-12-24T11:55:39 1 healing potions < 2) and 0 'gave up after 3 tries: refused (route_closed)'; but the follow-up town trip for the route kit is not shown (gave-up lines in both are no town portal or too weak causes); stays Verify, the trip line is the open part
