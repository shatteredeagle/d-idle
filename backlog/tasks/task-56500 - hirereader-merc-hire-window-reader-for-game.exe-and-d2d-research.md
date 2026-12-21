---
id: TASK-56500
title: 'hirereader: merc hire window reader for game.exe and d2d (research)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-11T06:17:00Z'
labels:
  - docs
  - research
  - lane-lab
dependencies: []
priority: medium
ordinal: 5650000
card: "hirereader"
no_milestone: "one-off research note"
branch: agent/hirereader
lane: next
verified: offline
evidence: "docs/research/merc-hire-reader-2026-12-11.md"
owns:
  - "docs/research/merc-hire-reader-2026-12-11.md"
  - "tools/emu/hrr_chain.py"
  - "tools/emu/hrr_model.py"
  - "tools/emu/hrr_run.sh"
exclusive: []
contracts: []
result: "closed: research trace and reader spec only (no PR candidate); the reader it specified landed in TASK-56700 (internal/d2dmerc)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Trace answers where the hire list lives in game.exe and what d2d does
- [x] #2 Reader spec, test plan, live capture recipe and cards
<!-- AC:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).

Backlog cleanup 2026-12-20 (bclean-verify5): Verify to Done (offline). closed: research trace and reader spec only (no PR candidate); the reader it specified landed in TASK-56700 (internal/d2dmerc).
