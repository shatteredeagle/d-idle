---
id: TASK-76338
title: 'dtlog-safety: input logging at the safety seam'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T21:37:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies:
  - TASK-76335
priority: medium
ordinal: 69569000
card: "dtlog-safety"
epic: epic-decisiontree
serves: "infra"
no_milestone: "decision-tree review 2027-01-02, owner decisions 2027-01-03"
branch: agent/dtlog-safety
lane: now
verify_by:
  - "unit-only"
  - "oracle:d2ddet-pair"
verified: U
owns:
  - "internal/combat/decisionlog.go"
  - "internal/combat/safetyrule.go"
  - "internal/combat/drinklog.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/research review of 2027-01-02 (systemic decision-tree review, section refs below) and owner decisions 2027-01-03 (architecture owner with veto tagged arch-ok; knob count becomes a failing gate; one lane per decision; dark/by_design rows enable or delete by one date; trip rule from the 2026-12-17 rule by replay plus one arm group; staged ladder stays on; measured runs use the product configuration; vendor reserve on pack plus stash gold). Review section 4.0 P-replay (the logged verdict is the old implementation, so no old code is kept) and Phase 0 step 3. The six log re-derivations of decideBase (539 lines) are replaced by the returned rule id; 260 portal decisions labelled life-or-belt and 120 abandon decisions labelled other in one Sorceress run become exact; the merc-down leave gets a decision line (today none, V M1 10). Prior cards, do not duplicate: TASK-75034 portalgate, TASK-75267 threatobs and the eight follow-on log-line cards listed under TASK-75278 fabletrack (each added one more line; this card completes the seam once). Knob freeze stays in force: no new knob, override or threshold unless the same change deletes one; the result gives counts before and after. No shadow, no switch between old and new path: the owner function and the deletion of the old path merge together. Proposed only: no code in this card's creation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Log record carries: the whole SafetyInput (26 fields; today 8 exact, 6 lossy, 12 missing, V R2 4.2) plus the post-Decide inputs (staged, portal back-off, merc state, curse, pack counts), the rule id returned by the function itself and the final verdict after every stage, on every change of verdict including to none
- [ ] #2 The change replaces an existing lossy line instead of adding a parallel one; line-count of the touched log sites before and after in the result
- [ ] #3 Proven neutral: commands-only pair identical on a pairable row (dtpairrows) with the logging build against the base build
- [ ] #4 No new knob, no behaviour change; go vet and go test -p 1 of the touched packages
<!-- AC:END -->
