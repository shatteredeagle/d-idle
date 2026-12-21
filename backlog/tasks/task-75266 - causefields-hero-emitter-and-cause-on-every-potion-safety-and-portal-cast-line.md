---
id: TASK-75266
title: >-
  causefields-hero: emitter and cause on every potion, safety and portal cast
  line
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-21T07:55:00Z'
updated_date: '2026-12-21T15:11:00Z'
labels:
  - bot
  - chore
  - lane-hero
dependencies: []
priority: medium
ordinal: 69151000
card: "causefields-hero"
no_milestone: "architecture review NOW set (owner approved 2026-12-20)"
branch: agent/causefields-hero
lane: next
ship: on
evidence: "go test -count=1 -p 1 ./internal/combat ./internal/resource/... (cause_test.go: potion, portal cast, refusal and skip lines per emitter on Sorceress and Paladin; decisions and keys sent identical); go vet; GOOS=windows go vet ./internal/combat"
live_check: "lane-lab: in the next arms, every combat potion, safety decision and portal cast line carries emitter and cause (safety decision is the bot half, causefields-bot)"
verified: U
result: "merged, not verified live: combat potion, not-drinking, portal cast and portal-refused lines carry emitter (guard, fight, boss) and cause; no decision changes. The bot-lane safety decision line and the boss runner tag are a patch in the report"

owns:
  - "internal/combat/fighter.go"
  - "internal/combat/safety.go"
  - "internal/combat/potioneffect.go"
  - "internal/combat/cause.go"
  - "internal/combat/cause_test.go"
  - "internal/combat/fight.go"
  - "internal/combat/nest.go"
  - "internal/combat/reflex.go"
  - "internal/combat/resource.go"
  - "internal/combat/hard.go"
  - "internal/combat/portalverb.go"
  - "internal/combat/evidence.go"
  - "internal/combat/evidence_test.go"
  - "internal/combat/guardevidence_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
R3 section 5.1 card 6 and 4.1 item 6 (Sonnet, S, no behaviour change). Why: E8, E9 and E12 each had to guess emitters from time proximity, and 25 percent of town trips never write a trip line (S E8; evidence E8-trips-scrolls.md, E9-emitters-arbiter.md). Metric: share of potion, safety and portal cast lines with an emitter (guard, fight, boss) and a cause: today unmeasured, target 100 percent. Seam: the bot half (causefields-bot, TASK-75246) depends on this card and lands after it. Freeze text: instrument only, no new knob, no decision changes; removal line: none needed because nothing is switchable; if the commands-only pair differs, revert.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Every combat potion and portal cast line in internal/combat carries emitter (guard, fight, boss) and cause (the bot-side safety decision line is the bot half)
- [x] #2 Unit test per emitter; no decision changes: decisions and keys sent identical (cause_test.go)
- [ ] #3 LIVE (lane-lab): in the next arms the potion, safety and portal cast lines carry emitter and cause
<!-- AC:END -->
