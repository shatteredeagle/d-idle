---
id: TASK-76338
title: 'dtlog-safety: input logging at the safety seam'
status: In Progress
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
  - "internal/combat/decisionlog_test.go"
  - "internal/combat/safety.go"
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
- [x] #2 The change replaces an existing lossy line instead of adding a parallel one; line-count of the touched log sites before and after in the result
- [ ] #3 Proven neutral: commands-only pair identical on a pairable row (dtpairrows) with the logging build against the base build
- [x] #4 No new knob, no behaviour change; go vet and go test -p 1 of the touched packages
<!-- AC:END -->

result: "Partial (log only, merged-not-verified-live). The `combat decision` line now carries `input=` (compact JSON of every SafetyInput field except Tune) and `tune=` (hash of CombatTuning). SafetyInput fields logged exactly 8 -> 25 exact + Tune by hash (26 covered); a test pins the field count at 26. Decision log lines: 1 site, unchanged count and rate limit (no new line); line grows about 330 -> about 1000 bytes. Not done in this card: post-Decide inputs (staged, back-off, merc, curse, pack counts), rule id from the function itself, verdict line on change to none, merc-down leave line, dtpairrows neutrality proof (AC1 rest, AC3). Files: internal/combat/decisionlog.go, decisionlog_test.go, safety.go (json:\"-\" tag on Tune, no behaviour change)."
evidence: "go vet ./internal/combat; go test -p 1 ./internal/combat ok; TestDecisionLineInputRoundTrip (Paladin+Sorceress), TestSafetyInputEncodeAllFields"
