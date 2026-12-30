---
id: TASK-76188
title: 'akaraholdscen: board scenario row, Akara reward held while Cain reward pending'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-30T14:22:00Z'
updated_date: '2026-12-30T14:42:00Z'
labels:
  - bot
  - drill
  - lane-bot
dependencies: []
priority: medium
ordinal: 69532000
card: "akaraholdscen"
serves: "infra"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/akaraholdscen
lane: next
verify: live
verified: offline
result: "merged, not verified live: board row board.akara-reward-held (Paladin, Sorceress) added with its tiers row and setup golden; offline tests green"
live_check: "Proving Ground row board.akara-reward-held on a sandbox hero: run log has 'quest board: search_for_cain/report waits for your hand-in tap' and no 'npc: talk' Akara reward pick"
started: 2026-12-30
controls: "free: a scenario row, not a measured run. Claim: the row exists and validates offline. Measured event, seeds 11 and 3, Paladin and Sorceress, clvl 17 banked hero (setup writes, mechanics evidence only); can-fail and decision rule: the log_line assert reads RED without the hold line, the live run decides"
owns:
  - "tools/provingground/scenarios/board.json"
  - "tools/provingground/golden/"
  - "tools/provingground/scenarios/tiers.json"
exclusive: []
contracts: []
evidence: "go test ./internal/scenario ./cmd/d2scenario on the worker host; live grep: quest board: search_for_cain/report waits for your hand-in tap"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 board.json row board.akara-reward-held validates and the setup golden is regenerated
- [x] #2 tools/preflight-local.sh clean
- [ ] #3 Live check: Proving Ground row board.akara-reward-held on a sandbox hero: run log has 'quest board: search_for_cain/report waits for your hand-in tap' and no 'npc: talk' Akara reward pick (live check)
<!-- AC:END -->
