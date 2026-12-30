---
id: TASK-76188
title: 'akaraholdscen: board scenario row, Akara reward held while Cain reward pending'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-30T14:22:00Z'
labels:
  - bot
  - drill
dependencies: []
priority: medium
ordinal: 69532000
card: "akaraholdscen"
serves: "infra"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/akaraholdscen
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "Proving Ground row board.akara-reward-held on a sandbox hero: run log has 'quest board: search_for_cain/report waits for your hand-in tap' and no 'npc: talk' Akara reward pick"
started: 2026-12-30
controls: TODO
owns:
  - "tools/provingground/scenarios/board.json"
  - "tools/provingground/golden/"
  - "tools/provingground/scenarios/tiers.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 board.json row board.akara-reward-held validates and the setup golden is regenerated
- [ ] #2 tools/preflight-local.sh clean
- [ ] #3 Live check: Proving Ground row board.akara-reward-held on a sandbox hero: run log has 'quest board: search_for_cain/report waits for your hand-in tap' and no 'npc: talk' Akara reward pick (live check)
<!-- AC:END -->
