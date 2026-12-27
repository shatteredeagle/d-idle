---
id: TASK-75970
title: >-
  rel0111fold: fold lane reviews and the G1 rule block into the 0.1.11 notes and
  cut checklist
status: Done
assignee:
  - credit-runner
created_date: '2026-12-27T15:49:00Z'
updated_date: '2026-12-27T17:30:00Z'
labels:
  - docs
  - research
  - lane-ship
dependencies: []
priority: high
ordinal: 69439000
card: "rel0111fold"
no_milestone: "release prep, docs only"
branch: agent/rel0111fold
lane: next
verified: U
result: "docs only, merged-not-published; lane-bot/hero/ui reviews folded into the 0.1.11 notes (no claim upgraded, not verified live); checklist gets the G1 rule block (8 of 10 per class, seven classes), a PROPOSED signs-it-may test and the list of rule text elsewhere (not edited). Not verified live."
evidence: "tools/preflight-local.sh; file:line citations read with git show origin/main"
owns:
  - "docs/process/cut-0.1.11-checklist.md"
  - "docs/releases/0.1.11.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Follow-up to rel0111prep (#4465). Docs only; nothing published.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/releases/0.1.11.md corrected from the lane-bot, lane-hero and lane-ui reviews (no unverified claim upgraded)
- [x] #2 docs/process/cut-0.1.11-checklist.md: G1 rule block next to the owner steps (steps list unchanged), gate wording 8 of 10 per class
<!-- AC:END -->
