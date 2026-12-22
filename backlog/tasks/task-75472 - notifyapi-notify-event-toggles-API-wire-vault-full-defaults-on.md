---
id: TASK-75472
title: 'notifyapi: notify event toggles API, wire vault-full, defaults on'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-22T23:35:00Z'
labels:
  - bot
  - feature
  - lane-api
milestone: m-19
dependencies:
  - TASK-75471
priority: medium
ordinal: 69255000
card: "notifyapi"
branch: agent/board-1222b
partial: true
partial_reason: "card only, work not started; stays open after the board batch merges"
result: 'not started: card only'
lane: next
verified: U
owns:
  - "internal/api/"
  - "docs/contracts/backend-contract.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner decision 2026-12-22 (card notifydefaults): hero-died, needs-attention and vault-full notifications are all on by default; the vault-full event is listed but not wired today. Additive only. Done when: toggles served and persisted, vault-full fires, defaults documented.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Read and write API for the notify event toggles (hero-died, needs-attention, vault-full); values persisted across restart; documented in docs/contracts/backend-contract.md
- [ ] #2 The vault-full event is wired and fires when the vault fills
- [ ] #3 All three default ON and the defaults are documented; tests cover read, write, persistence, defaults and the vault-full trigger; no existing field changes
<!-- AC:END -->
