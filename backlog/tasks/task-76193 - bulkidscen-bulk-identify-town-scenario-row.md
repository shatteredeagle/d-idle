---
id: TASK-76193
title: 'bulkidscen: bulk identify town scenario row'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-30T14:49:00Z'
labels:
  - bot
  - drill
  - lane-bot
dependencies: []
priority: medium
ordinal: 69533000
card: "bulkidscen"
serves: "evidence"
no_milestone: "scenario data row, lab runs it later"
branch: agent/bulkidscen
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "run bulkid.cain-trip on a lab slot unmeasured: grep 'bulkid trip' in the bot log shows identified>=1 and no 'bulkid scrolls' with bought>=1"
started: 2026-12-30
controls: TODO
owns:
  - "tools/provingground/scenarios/bulkid.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 row bulkid.cain-trip added (Cain trip, policy 1) with tiers entry and golden line
- [ ] #2 scenario validate, runner tests and preflight clean
- [ ] #3 Live check: run bulkid.cain-trip on a lab slot unmeasured: grep 'bulkid trip' in the bot log shows identified>=1 and no 'bulkid scrolls' with bought>=1 (live check)
<!-- AC:END -->
