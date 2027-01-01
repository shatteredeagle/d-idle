---
id: TASK-76378
title: 'epic-decisiontree: one owner per bot decision, deletion first, governance that prevents drift (systemic review implementation)'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T22:20:00Z'
labels:
  - docs
  - chore
dependencies: []
priority: high
ordinal: 69604000
card: "epic-decisiontree"
serves: "infra"
no_milestone: "epic"
branch: agent/revcards
lane: now
verified: U
result: "epic opened 2027-01-03: doc docs/epics/epic-decisiontree.md, 36 child cards with epic key, counters to beat in the doc (not verified live; phases not started beyond mercchurn/chickenpct/stagedladder)"
partial: true
partial_reason: "epic: stays open until the phases are Done; the boxes are ticked by the weekly report"
owns:
  - "docs/epics/epic-decisiontree.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner order 2027-01-02/03: as deep as possible, find the systemic root and fix upwards so the design does not drift back to more controls. Source: the systemic decision-tree review (report kept outside the repo; counts in decisions.md section 2027-01-03). Plan: deletion first, no switch, no shadow; nothing deleted on a grep (golden + lockstep pair decide); one architecture owner with an arch-ok veto; the knob count is a failing gate; one lane per decision. Children: the 36 dt* cards (carrier TASK-76376) plus stagedladder TASK-76348, chickenpct TASK-76300 and mercchurn TASK-76297 (merged). Supersedes the stalled consolidation items of the 2026-12-20 review (tracker TASK-75278 fabletrack). Pinned: drive this epic, report its counters every week.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Phase 0 instruments and the failing knob-count gate exist (cards 76335-76356 Done)
- [ ] #2 Phase 1 dead stock deleted for all seven decisions with golden or differential proof (76357-76363)
- [ ] #3 Phase 2 one owner function per decision, thresholds in one data place (76364-76373)
- [ ] #4 Phase 3 owner decisions executed: trip rule, staged ladder, vendor reserve, dark rows by the date, lab equals product (76365, 76370, 76372, 76374 via 76348, 76375)
- [ ] #5 Measured: knob rows, governed data leaves, decision sites and dark rows each below the 2027-01-03 baseline; Barbarian G1 re-run with deaths by gate reported
<!-- AC:END -->
