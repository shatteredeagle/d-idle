---
id: TASK-76273
title: 'portalcast2: portal cast refusals 2.2-3.3 per vh against under 2, options inside the guard'
status: Verify
assignee:
  - credit-runner
created_date: '2027-01-01T09:59:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies: []
priority: medium
ordinal: 69558000
card: "portalcast2"
serves: "player:the hero acts on a leave verdict instead of repeating it"
no_milestone: "fabletrack TASK-75278 gate 3"
branch: agent/portalcast2
lane: next
verify: live
verified: U
result: "Analysis only, no code change; verified offline on the 3 sorc-b arm logs (docs/portalcast2.md), not verified live; lab re-read of refusals per vh at the owner-chosen setting is open."
evidence: "python replay of the arm bot logs; the worker host: go test -p 1 ./internal/resource ./internal/combat ok"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "lab sorc-b read: refusals per vh"
started: 2027-01-01
owns:
  - "internal/resource/castguard.go"
  - "internal/combat/castguard.go"
  - "docs/portalcast2.md"
exclusive: []
contracts: []
updated_date: '2027-01-01 17:01'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Refusals in the 3 sorc-b arms classified: repeats vs real, with numbers
- [x] #2 Options inside the guard measured against the arm logs; the knob decision written as an owner proposal
- [x] #3 Tests of internal/resource and internal/combat pass
- [ ] #4 Live check: lab sorc-b read: refusals per vh (live check)
<!-- AC:END -->
