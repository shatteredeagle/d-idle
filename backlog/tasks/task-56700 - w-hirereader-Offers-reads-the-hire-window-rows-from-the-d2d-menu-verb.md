---
id: TASK-56700
title: 'w-hirereader: Offers() reads the hire window rows from the d2d menu verb'
status: Done
assignee:
  - live-agent
created_date: '2026-12-11T12:00:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies: []
priority: medium
card: "w-hirereader"
branch: agent/w-hirereader
lane: later
no_milestone: "0.1.9 held reader, no hiring behaviour"
live_check: "capture of a full hire window through the d2d menu verb with aura and rows 8 to 10 (box 2); needs an Act 2 hire window open"
verified: offline
result: "merged, not verified live: offline: merc menu Reader tested with a fixture, rows partly derived (U), no live hire was read. Earlier result: Reader only: Reader.Menu plus ParseOffers and Affordable in internal/d2dmerc, fixture testdata/menu_hire.txt (rows partly derived from the formatter text, U). Offline tests only, not verified live; nothing hires, no knob."
evidence: "merged on origin/main, commit 4b49bcbe6 (Merge agent/w-hirereader: Merge origin/main); closed by the stale-claim sweep, nothing re-run"
partial: true
partial_reason: "closed as merged, not verified live (board-drift-1229c): the unticked box needs a live or earned run, tracked in docs/live-checks.md"
owns:
  - "internal/d2dmerc/**"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Offers() on d2d parses the open hire window from the menu verb (name, level, price) behind the existing Reader interface.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 parse ok, fail closed naming the line, affordability, tests red on the stub base
- [ ] #2 live capture of a full window (aura, rows 8 to 10) stays open
<!-- AC:END -->

Backlog cleanup 2026-12-20 (bclean-verify5): stays Verify, lane later. Live check: capture of a full hire window through the d2d menu verb with aura and rows 8 to 10 (box 2); needs an Act 2 hire window open
