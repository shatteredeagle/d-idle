---
id: TASK-75392
title: 'kitgaterecheck: re-verify the mana-trip draft claims against current main'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-22T17:28:00Z'
updated_date: '2026-12-22T19:18:00Z'
labels:
  - docs
  - research
  - lane-bot
dependencies: []
priority: medium
ordinal: 69231000
card: "kitgaterecheck"
no_milestone: "docs probe, no initiative"
branch: agent/kitgaterecheck
lane: next
verify: live
verified: offline
result: "docs only: draft re-checked against main 5a8a026f1b; claim 3a (kit gate ignores pack mana) survives, card kitcountmp filed; no live run"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "none: docs only, claims checked against code on main"
owns:
  - "docs/probes/kitgate-recheck-2026-12-22.md"
exclusive: []
contracts: []
evidence: "read kitgate.go, beltrepair.go, supply/count.go, cards 75337 and 75268; verified offline 2026-12-25 (verifysprint): docs-only; docs/probes/kitgate-recheck-2026-12-22.md present, merge 050cd94c2a"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the draft predates beltmp and manatripgate. Done when: docs/probes/kitgate-recheck-2026-12-22.md exists.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Every claim of the 2026-12-21 draft marked V, stale or U with its source
- [x] #2 Live check: none: docs only, claims checked against code on main (live check)
<!-- AC:END -->
