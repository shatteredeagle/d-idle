---
id: TASK-18300
title: 'fightmerc: the Fighting summary shows the hired mercenary and the gear line'
status: Done
assignee:
  - live-agent
created_date: '2026-12-08T12:00:00Z'
labels:
  - watch
  - feature
  - unverified-live
  - lane-api
dependencies: []
priority: medium
ordinal: 15002200
card: "fightmerc"
no_milestone: "follows uifighting (TASK-17300)"
branch: agent/fightmerc
lane: next
lane_note: "same stale fightcheck.py as TASK-17300; offline TestLoadoutSummary passes"
live_check: "After the fightcheck.py regex fix named on TASK-17300: python3 -I tools/uishots/fightcheck.py passes and the summary shows the Mercenary and Gear lines (Sorceress 'not read yet', Paladin merc plus gear); desk wiring is TASK-19200."
wireframe: n/a
owns:
  - "internal/watch/loadoutapi.go"
  - "internal/watch/loadoutsummary.go"
  - "internal/watch/loadoutsummary_test.go"
  - "tools/uishots/fixtures_loadout.go"
  - "tools/uishots/fightcheck.py"
  - "backlog/tasks/task-18300 - fightmerc-the-Fighting-summary-shows-the-hired-mercenary-and-the-gear-line.md"
exclusive: []
contracts: []
result: "Done: fixture proof (fightcheck.py 6 ok per class on 8c98abb7e5); AC3 live check carried by TASK-19200 (owner decision 2026-12-28, drift triage Q9). Offline TestLoadoutSummary passes."
evidence: "python3 -I tools/uishots/fightcheck.py 6 ok on both fixture classes (2026-12-24 verifybatch1, tip 8c98abb7e5); owner decision 2026-12-28, drift triage Q9"
verified: offline
partial: true
partial_reason: "AC3 live check carried by TASK-19200 (owner decision 2026-12-28, drift triage Q9)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Fighting summary says nothing of the mercenary or the worn gear. Done when: two summary lines show read values or "not read yet", fightcheck covers both, height and asset gates pass.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Mercenary and Gear lines in the summary, unread parts say not read yet
- [x] #2 fightcheck and fixtures cover Sorceress (full) and Paladin (gear unread)
- [ ] #3 desk wiring to real merc and gear data (a follow-up card; live check)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).

Verify batch 2026-12-24 (verifybatch1, tip 8c98abb7e5): fightcheck.py 6 ok on both fixture classes incl. the Mercenary and Gear line asserts (390 and 1280 px); AC3 desk wiring is TASK-19200, still open, so the card stays Verify
