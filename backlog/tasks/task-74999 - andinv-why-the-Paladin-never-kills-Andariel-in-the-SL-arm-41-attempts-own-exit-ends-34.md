---
id: TASK-74999
title: >-
  andinv: why the Paladin never kills Andariel in the SL arm (41 attempts, own
  exit ends 34)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T23:28:00Z'
updated_date: '2026-12-17T23:55:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 68988000
card: "andinv"
no_milestone: "one-off research for the owner's Andariel question"
branch: agent/andinv
lane: next
verified: U
owns:
  - "docs/research/andariel-pal-retreat-2026-12-17.md"
exclusive: []
contracts: []
result: "docs only, nothing verified live: of 41 attempts the hero reached melee range in 3 (Andariel best 76%); the rest end in the Catacombs 4 door crowd at the 45% stage retreat, then an emergency (belt 0) trip cancels the walk; no aura active all run, dagger and belt only; ranked fixes in the doc"
evidence: "bot log ~/.cache/andyrecert/day-2026-12-17-X/level.fresh-andariel-b-recert-6123 (boss run / boss decision / town trip lines counted with python3 -I), code read at origin/main 1c5fbed22, tools/preflight-local.sh"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner asked why the SL-arm Paladin (seed 6123, 41 Andariel attempts) never kills her. Done when: the doc answers the five questions from the bot log with file:line and V/S/U tags and ends in a ranked fix list.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Doc answers the five brief questions with file:line and V/S/U tags
- [x] #2 Ranked fix list with data vs code, files, build scope, risk
<!-- AC:END -->
