---
id: TASK-76262
title: 'portalcast: does the town portal cast guard exposure carry a cast term that does not exist'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-31T23:38:00Z'
labels:
  - bot
  - research
  - lane-hero
dependencies: []
priority: medium
ordinal: 69553000
card: "portalcast"
serves: "player:the hero acts on a leave verdict instead of repeating it"
no_milestone: "fabletrack TASK-75278 gate 3"
branch: agent/portalcast
lane: next
verify: live
verified: U
result: "Not confirmed, no code change. Mode 0 ships; exposure is 4.0 s since portalms (2000+2000), mode 3 (dark) 3.5 s. The 2000 ms cast is already click-walk-load; cast 0 gives 2.0 s, below the measured trip median (V code read, nothing live). Proposal in docs/portalcast.md. Live read open: refusals per vh on sorc-b vs gate 3 (under 2)."
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "lab read: portal cast refusals per virtual hour on a sorc-b group against fabletrack gate 3 (under 2)"
started: 2026-12-31
owns:
  - "internal/resource/castguard.go"
  - "internal/combat/castguard.go"
  - "docs/portalcast.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Establish which castGuardMode ships and the ExposureSec each path uses (code read)
- [x] #2 Verdict on a click-path cast term of 0, with numbers; code changed only if confirmed
- [ ] #3 Live check: lab read: portal cast refusals per virtual hour on a sorc-b group against fabletrack gate 3 (under 2) (live check)
<!-- AC:END -->
