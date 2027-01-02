---
id: TASK-76340
title: 'dtlog-merc: input logging at the merc seam'
status: Verify
assignee:
  - credit-runner
created_date: '2027-01-01T21:39:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies: []
priority: medium
ordinal: 69571000
card: "dtlog-merc"
epic: epic-decisiontree
serves: "infra"
no_milestone: "decision-tree review 2027-01-02, owner decisions 2027-01-03"
branch: agent/dtlogmerc
lane: now
verify_by:
  - "unit-only"
  - "oracle:d2ddet-pair"
verified: U
owns:
  - "internal/merc/reviveinput.go"
  - "internal/merc/reviveinput_test.go"
  - "internal/merc/logs.go"
  - "cmd/d2bot/mercwire.go"
partial: true
partial_reason: "AC3 (neutral pair on a pairable row, dtpairrows) is the lab's; the log text is built after the verdict so no pair was needed by this code Live merc lines with input= cannot be observed (no runnable revive row): unit round trip only."
result: "merged-ready, not verified live. The `merc: revive skipped` and `merc: revived` lines now end with ` input=<json> tune=<hash>` (MercState fields ShouldRevive reads, the whole Ctx minus Knobs, the quote argument; knob set as KnobsHash); the reason already names the bar that fired and need= its value. Same line kinds, no new line type. Line sites before/after: 2 emitters (LogReviveSkipped, LogRevived), 4 call sites, 0 added. Merc inputs logged: before 3 (price, gold, need); after the full ShouldRevive argument set. Bytes per skip line over the 28-line fixture: mean 67 -> 273. Not logged: ShouldHire inputs (the rehire path has no decision line; needs a new line type or attrs on `merc: hired`, asked in report). NAMED GAP (coordinator decision 2027-01-04, relayed): the ShouldHire/rehire inputs are not logged: that path has no decision line, only 'merc: hired' (fires on success only), and a new line type is not allowed under the knob freeze; what would close it: attributes on the hire outcome line or a hire decision line, once the freeze or the owner allows a new line. AC3 limit (lab, coordinator-relayed, not run by me): commands neutral on barbdual + det (lab's pair running); live merc lines NOT observed with input=: merc.revive is a behaviour catalogue entry, not a runnable Proving Ground row, and the only revive-path rows are the 4000-vmin level rows (too heavy for a pair); the proof is the unit round trip only (reviveinput_test.go, all 7 bars replayed to the logged verdict)."
evidence: "go test -p 1 ./internal/merc (TestReviveAttrsRoundTrip: Barbarian+Sorceress, all 7 bars replay to the logged verdict and price; TestKnobsHashStable); go vet ./internal/merc ./cmd/d2bot; go test -short -run Merc ./cmd/d2bot; python3 -I tools/ci/decisionbudget.py --strict ok (K 552, D 2233, L 562 unchanged)"
exclusive: []
contracts: []
updated_date: '2027-01-02 04:20'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/research review of 2027-01-02 (systemic decision-tree review, section refs below) and owner decisions 2027-01-03 (architecture owner with veto tagged arch-ok; knob count becomes a failing gate; one lane per decision; dark/by_design rows enable or delete by one date; trip rule from the 2026-12-17 rule by replay plus one arm group; staged ladder stays on; measured runs use the product configuration; vendor reserve on pack plus stash gold). Review section 4.0 P-replay (the logged verdict is the old implementation, so no old code is kept) and Phase 0 step 3. The display-only survival.Ledger.Revive model contradicts the real policy in 297 of 302 lines (V M4 R9); this record replaces it as the log source. Prior cards, do not duplicate: TASK-75034 portalgate, TASK-75267 threatobs and the eight follow-on log-line cards listed under TASK-75278 fabletrack (each added one more line; this card completes the seam once). Knob freeze stays in force: no new knob, override or threshold unless the same change deletes one; the result gives counts before and after. No shadow, no switch between old and new path: the owner function and the deletion of the old path merge together. Proposed only: no code in this card's creation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Log record carries: the mercCtx at each ShouldRevive call, with the revive bar that fired
- [x] #2 The change replaces an existing lossy line instead of adding a parallel one; line-count of the touched log sites before and after in the result
- [ ] #3 Proven neutral: commands-only pair identical on a pairable row (dtpairrows) with the logging build against the base build
- [x] #4 No new knob, no behaviour change; go vet and go test -p 1 of the touched packages
<!-- AC:END -->
