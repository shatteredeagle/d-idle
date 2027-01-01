---
id: TASK-76340
title: 'dtlog-merc: input logging at the merc seam'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T21:39:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies:
  - TASK-76335
priority: medium
ordinal: 69571000
card: "dtlog-merc"
epic: epic-decisiontree
serves: "infra"
no_milestone: "decision-tree review 2027-01-02, owner decisions 2027-01-03"
branch: agent/dtlog-merc
lane: now
verify_by:
  - "unit-only"
  - "oracle:d2ddet-pair"
verified: U
owns:
  - "internal/combat/mercfield.go"
  - "internal/merc/logs.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/research review of 2027-01-02 (systemic decision-tree review, section refs below) and owner decisions 2027-01-03 (architecture owner with veto tagged arch-ok; knob count becomes a failing gate; one lane per decision; dark/by_design rows enable or delete by one date; trip rule from the 2026-12-17 rule by replay plus one arm group; staged ladder stays on; measured runs use the product configuration; vendor reserve on pack plus stash gold). Review section 4.0 P-replay (the logged verdict is the old implementation, so no old code is kept) and Phase 0 step 3. The display-only survival.Ledger.Revive model contradicts the real policy in 297 of 302 lines (V M4 R9); this record replaces it as the log source. Prior cards, do not duplicate: TASK-75034 portalgate, TASK-75267 threatobs and the eight follow-on log-line cards listed under TASK-75278 fabletrack (each added one more line; this card completes the seam once). Knob freeze stays in force: no new knob, override or threshold unless the same change deletes one; the result gives counts before and after. No shadow, no switch between old and new path: the owner function and the deletion of the old path merge together. Proposed only: no code in this card's creation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Log record carries: the mercCtx at each ShouldRevive call, with the revive bar that fired
- [ ] #2 The change replaces an existing lossy line instead of adding a parallel one; line-count of the touched log sites before and after in the result
- [ ] #3 Proven neutral: commands-only pair identical on a pairable row (dtpairrows) with the logging build against the base build
- [ ] #4 No new knob, no behaviour change; go vet and go test -p 1 of the touched packages
<!-- AC:END -->
