---
id: TASK-75366
title: 'procmeasure: re-run the E1 and E4 process measurements on days 8 to 14 and compare with the review'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-22T14:02:00Z'
labels:
  - docs
  - probe
  - lane-ops
dependencies: []
priority: medium
ordinal: 69224000
card: "procmeasure"
no_milestone: "Fable gap closure 2026-12-22 (owner order: every review recommendation implemented); tracker TASK-75278"
branch: agent/procmeasure
lane: next
due: 2026-12-29
verified: U
controls: TODO
owns:
  - "docs/probes/process-remeasure-2026-12-29.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Process review R1 section 4 days 11 to 14 and section 5 (coordinator re-measures). Read-only; Haiku collects, Sonnet writes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 From queue.jsonl, events.jsonl, worker.log and git history of origin/main for 2026-12-29 to 2027-01-04: wait queued to merged, red-main hours, status-sync commits on main, hygiene refusals at add, second-pass count; each next to the 2026-12-14 to 12-21 figure of E1 to E4
- [ ] #2 R1 section 5 unknowns answered or named U: card start stamps, preflight attempts per card, batch outcomes, quiet ticks, the retrycaplab 235 min wait cause
- [ ] #3 A verdict per R1 recommendation 1 to 10: measured gain, unchanged, or not yet enabled (the worker env switches MERGE_FOLD_DONE and AUTO_DONE_HYGIENE are 0 on 2026-12-22)
<!-- AC:END -->
