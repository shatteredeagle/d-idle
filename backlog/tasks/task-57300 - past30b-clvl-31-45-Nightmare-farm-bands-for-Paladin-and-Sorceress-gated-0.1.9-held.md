---
id: TASK-57300
title: 'past30b: clvl 31-45 Nightmare farm bands for Paladin and Sorceress, gated (0.1.9, held)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-11T05:00:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: medium
ordinal: 36905000
card: "past30b"
no_milestone: "0.1.9 held, never queue before the 0.1.8 cut"
branch: agent/land019-p7
lane: later
live_check: "Nightmare run at clvl 38-44 for Paladin or Sorceress: gated farm band row is taken when resist gate holds and skipped otherwise; needs a Nightmare hero"
owns:
  - "internal/plandata/farmband.json"
  - "internal/plandata/farmband.go"
  - "internal/plandata/farmband_gates_test.go"
  - "internal/bot/plan_farmband.go"
  - "internal/bot/plan_farmband_nm_test.go"
  - "docs/research/farmband-past30b-2026-12-11.md"
exclusive: []
contracts: []
result: "merged, not verified live; reopen when a Nightmare hero exists (owner decision 2026-12-28, drift triage Q3). Rows: two gated Nightmare farm bands for Paladin and Sorceress, fail closed."
evidence: "merged via queue #3161 (commit 0f60479, 2026-12-13); owner decision 2026-12-28, drift triage Q3"
verified: U
partial: true
partial_reason: "live Nightmare run needs a Nightmare hero, none exists in the current plan; reopen then (owner decision 2026-12-28, drift triage Q3)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Data for the farmgates schema: see docs/research/farmband-past30b-2026-12-11.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 gated Nightmare rows for Paladin and Sorceress only, no drop needed
- [x] #2 tests at clvl 31/36/41/44 meeting and not meeting the gates, red on the base
- [x] #3 d2d-style displayed snapshot test (raw 30 + penalty -40 = -10 meets, -11 misses, poison -41 misses), red on the raw 30 floors
<!-- AC:END -->

Backlog cleanup 2026-12-20 (bclean-verify5): stays Verify, lane later. Live check: Nightmare run at clvl 38-44 for Paladin or Sorceress: gated farm band row is taken when resist gate holds and skipped otherwise; needs a Nightmare hero
