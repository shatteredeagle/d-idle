---
id: TASK-76345
title: 'dtbaseline: promote the R4 scanner to the standing panel, freeze the baseline'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T21:42:00Z'
labels:
  - bot
  - probe
  - lane-lab
dependencies: []
priority: medium
ordinal: 69574000
card: "dtbaseline"
epic: epic-decisiontree
serves: "infra"
no_milestone: "decision-tree review 2027-01-02, owner decisions 2027-01-03"
branch: agent/dtbaseline
lane: next
verify_by:
  - "ops-run"
verified: U
controls: TODO
owns:
  - "tools/churn/"
  - "docs/probes/dt-baseline.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/research review of 2027-01-02 (systemic decision-tree review, section refs below) and owner decisions 2027-01-03 (architecture owner with veto tagged arch-ok; knob count becomes a failing gate; one lane per decision; dark/by_design rows enable or delete by one date; trip rule from the 2026-12-17 rule by replay plus one arm group; staged ladder stays on; measured runs use the product configuration; vendor reserve on pack plus stash gold). Review section 4.0 P-arms and Phase 0 step 4. Prior card: TASK-75278 fabletrack (panel item). The baseline is the 'before' side of every Phase 2 and Phase 3 behaviour card. Knob freeze stays in force: no new knob, override or threshold unless the same change deletes one; the result gives counts before and after. No shadow, no switch between old and new path: the owner function and the deletion of the old path merge together. Proposed only: no code in this card's creation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The R4 waste scanner (~/.cache/tick/decision-tree/R4-scan.py, copy it into the repo under tools/) replaces the churnmetric sliver (sees 5.2% of entries, V R4 8); it prints entries per game minute, game minutes in town by emitter, share of entries followed by an entry before a kill, zero-spend share, belt at the decision, deaths per 100 game minutes, deaths by gate
- [ ] #2 The finished att4 group is re-scanned and the baseline table (Barbarian, Sorceress, Paladin groups; per-arm spread) is frozen in docs/probes/dt-baseline.md
- [ ] #3 Baseline numbers recorded: town entries per game minute 0.31 / 0.34 / 0.29, guard entries followed by an entry 27%, entry-to-first-kill 24.1% / 21.7% (review section 1.1, to be re-read)
<!-- AC:END -->
