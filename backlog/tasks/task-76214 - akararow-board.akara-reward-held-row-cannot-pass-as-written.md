---
id: TASK-76214
title: 'akararow: board.akara-reward-held row cannot pass as written'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-31T05:40:00Z'
labels:
  - bot
  - drill
  - lane-bot
dependencies: []
priority: medium
ordinal: 69542000
card: "akararow"
serves: "infra"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/akararow
lane: next
evidence: go run ./cmd/d2scenario validate (453 scenarios ok); setup-golden -write
verify: live
verified: offline
result: "merged, not verified live: board.akara-reward-held setup now packs 8 hp2 + 8 mp2 so no pack-buffer town trip visits Akara before the hold; asserts unchanged; offline validate green"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "Proving Ground row board.akara-reward-held, Paladin 11 and Sorceress 3: hold line present, reply 0 ok, no Akara reward talk"
started: 2026-12-31
controls: TODO
owns:
  - "tools/provingground/scenarios/board.json"
  - "tools/provingground/golden/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the setup hero needed a pack-buffer resupply at Akara at start (healing 4/6), which paid the reward (0x800e to 0x800d) before the hold. Done when: the setup carries a full pack kit so no town chore visits Akara.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Setup gives 8 hp2 and 8 mp2; asserts unchanged; validate and golden regenerated
- [ ] #2 Live check: Proving Ground row board.akara-reward-held, Paladin 11 and Sorceress 3: hold line present, reply 0 ok, no Akara reward talk (live check)
<!-- AC:END -->
