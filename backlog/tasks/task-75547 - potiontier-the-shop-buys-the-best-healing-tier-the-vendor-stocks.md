---
id: TASK-75547
title: 'potiontier: the shop buys the best healing tier the vendor stocks'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-23T13:01:00Z'
updated_date: '2026-12-23T14:43:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies: []
priority: medium
ordinal: 69300000
card: "potiontier"
no_milestone: "follow-up cards of the amazonboss2 study (TASK-75542)"
branch: agent/potiontier
lane: next
verify: live
verified: U
result: "study done, no code change: Akara stocks only Minor Healing/Mana (1540 stock lines, V), pickPotion already takes the best tier in stock; merged, not verified live. Parked (coordinator 2026-12-23): wiring potionact, since Act 2 cannot be reached before Andariel in the Act 1 rows. Act 1 lever is card potionpackbelt (TASK-75553)."
evidence: "docs/probes/potiontier-study-2026-12-23.md; zstdcat of the seed 6212 bot log, grep shop: potion stock"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "an earned Amazon run buys Light Healing or better once the vendor stocks it"
started: 2026-12-23
owns:
  - "docs/probes/potiontier-study-2026-12-23.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: docs/probes/amazonboss2-cause-2026-12-23.md finding 3 (the shop bought only Minor Healing for a clvl 19 hero; check Light Healing at the vendor and belt use). Study first: vendor stock per act and level; owns is a first guess. Hero lane.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 doc line or test says which tier the vendor stocks and why only Minor was bought
- [x] #2 (reworded: no code change) plan already buys the highest tier in stock (shop.go:206); hash unchanged, 91c76e41246d
- [ ] #3 Live check: an earned Amazon run buys Light Healing or better once the vendor stocks it (live check)
<!-- AC:END -->
