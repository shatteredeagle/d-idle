---
id: TASK-76338
title: 'dtlog-safety: input logging at the safety seam'
status: Verify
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
branch: agent/dtlogsafety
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
  - "internal/combat/fighter.go"
exclusive: []
contracts: []
result: "Partial (log only, merged-not-verified-live). The `combat decision` line carries `input=` (zero-stripped JSON of every SafetyInput field except Tune) and `tune=` (hash of the input's own Tune; the harness tune differs because safety() derives it from profile rule and band). SafetyInput fields exact: 8 -> 26 exact + Tune by hash (27 fields since stagedfix added BossFinish). Line size measured on the test line: 293 -> 683 bytes (time prefix included), rate limited to 1 line per action per second. Added post-Decide attrs (portal_backoff, pack_backoff, curse, pack_hp, pack_rv), lines for the curse-retreat, potion-policy and soft-no-leave stages (same line type), and one rule=none line on each change to none. Open for AC1: the rule id returned by the function itself (needs the decideBase refactor, the owner-function card) and the merc state (mercchurn removed the merc rule: AC text should drop it). Files: internal/combat/decisionlog.go, decisionlog_test.go, safety.go (json tag), fighter.go (two fields, four call sites). AC3 (lab neutral pair, reported by the coordinator 2027-01-03, not run by this agent; dirs ~/.cache/andyrecert/exp-pgds-2027-01-01/{log1,log2,base1,base2}, row loadout.barbarian-dualswap, 2 runs each, commands-only, final tick ignored): log vs log, base vs base and cross identical both ways; 20 of 20 decision lines carry input=. Volume (read by this agent from the four bot.log files, 13 minute lines per run, same 128 kills in all four): base 10 decision lines (1 drink-life crowd, 7 drink-life life-line, 2 town-portal life-or-belt) = 0.77 per game minute; logging build 20 = 1.54 per game minute. The 10 extra lines are all rule=none (7 fight, 3 guard), one per acting line, i.e. one per episode ending, not per tick; no curse-retreat, potion-policy or soft-no-leave lines occurred in this row. Acceptable as is, no dedup added. Correction to the earlier wording: the rule=none lines and the three stage lines are new LINES of the existing `combat decision` type, not a new line type; the line count of the touched site therefore rises (10 -> 20 here), not stays."
evidence: "go vet ./internal/combat; go test -p 1 ./internal/combat ok; TestDecisionLineInputRoundTrip, TestSafetyInputEncodeAllFields, TestDecisionLineNoneAndSize; lab neutral pair (coordinator report 2027-01-03)"
partial: true
partial_reason: "AC1 open: the rule id needs the decideBase refactor (owner-function card) and the card text still lists the merc state (rule removed by mercchurn)"
updated_date: '2027-01-02 01:29'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/research review of 2027-01-02 (systemic decision-tree review, section refs below) and owner decisions 2027-01-03 (architecture owner with veto tagged arch-ok; knob count becomes a failing gate; one lane per decision; dark/by_design rows enable or delete by one date; trip rule from the 2026-12-17 rule by replay plus one arm group; staged ladder stays on; measured runs use the product configuration; vendor reserve on pack plus stash gold). Review section 4.0 P-replay (the logged verdict is the old implementation, so no old code is kept) and Phase 0 step 3. The six log re-derivations of decideBase (539 lines) are replaced by the returned rule id; 260 portal decisions labelled life-or-belt and 120 abandon decisions labelled other in one Sorceress run become exact; the merc-down leave gets a decision line (today none, V M1 10). Prior cards, do not duplicate: TASK-75034 portalgate, TASK-75267 threatobs and the eight follow-on log-line cards listed under TASK-75278 fabletrack (each added one more line; this card completes the seam once). Knob freeze stays in force: no new knob, override or threshold unless the same change deletes one; the result gives counts before and after. No shadow, no switch between old and new path: the owner function and the deletion of the old path merge together. Proposed only: no code in this card's creation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Log record carries: the whole SafetyInput (26 fields; today 8 exact, 6 lossy, 12 missing, V R2 4.2) plus the post-Decide inputs (staged, portal back-off, merc state, curse, pack counts), the rule id returned by the function itself and the final verdict after every stage, on every change of verdict including to none
- [x] #2 The change replaces an existing lossy line instead of adding a parallel one; line-count of the touched log sites before and after in the result
- [x] #3 Proven neutral: commands-only pair identical on a pairable row (dtpairrows) with the logging build against the base build
- [x] #4 No new knob, no behaviour change; go vet and go test -p 1 of the touched packages
<!-- AC:END -->

