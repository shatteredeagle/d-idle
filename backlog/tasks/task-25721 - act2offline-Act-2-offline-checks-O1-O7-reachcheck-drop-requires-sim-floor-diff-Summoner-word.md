---
id: TASK-25721
title: >-
  act2offline: Act 2 offline checks O1-O7 (reachcheck, drop-requires sim, floor
  diff, Summoner word)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-09T05:16:00Z'
updated_date: '2026-12-10T13:37:00Z'
labels:
  - docs
  - probe
dependencies: []
priority: medium
ordinal: 25612000
card: "act2offline"
no_milestone: "probe card of act2val"
branch: agent/act2offline
lane: next
verified: U
controls: "free: status-only close of a card whose work merged earlier; nothing measured here"
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "docs/probes/act2-offline-2026-12-09.md"
exclusive: []
contracts: []
result: "O1-O7 run offline, not live: O1-O4 green; O5 fork word is right and the bot/drill expectation wrong; O6 seven floor conflicts; O7 Radament deadlocks the board without the knob; six ranked fix cards in the doc"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 O1-O7 run or marked U with a verdict each
- [x] #2 ranked fix-card list in the probe doc
<!-- AC:END -->
