---
id: TASK-76341
title: 'dtlog-bossstart: input logging at the bossstart seam'
status: Verify
assignee:
  - credit-runner
created_date: '2027-01-01T21:40:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies:
  - TASK-76335
priority: medium
ordinal: 69572000
card: "dtlog-bossstart"
epic: epic-decisiontree
serves: "infra"
no_milestone: "decision-tree review 2027-01-02, owner decisions 2027-01-03"
branch: agent/dtlog-bossstart
lane: now
verify_by:
  - "unit-only"
  - "oracle:d2ddet-pair"
verified: U
owns:
  - "internal/bot/questboard.go"
  - "internal/boss/lines.go"
  - "internal/bot/bossstartnote_test.go"
exclusive: []
contracts: []
partial: true
partial_reason: "AC3 needs the dtpairrows pair harness (TASK-76335); the logging build is ready to test at this commit"
result: "merged-not-verified-live: one `boss start` record (kind run|auto start|blocked, quest, chunk, why, margin word, merc, boss, level, healing, portals, act gate row numbers) replaces the boardNote lines of boss chunks at the three board seams (bossStartNote in questboard.go); non-boss chunks keep the old line. Knobs 0 new, decision paths 0 new, behaviour unchanged. Log sites of the seam: 3 boardNote calls before, 3 bossStartNote calls after (each writes one line, never two). AC3 (pair neutrality) NOT ticked: needs the dtpairrows harness (TASK-76335)."
evidence: "go vet ./internal/bot; go test -short -p 1 ./internal/bot; TestBossStartRecord (Paladin, Sorceress)"
updated_date: '2027-01-02 00:25'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/research review of 2027-01-02 (systemic decision-tree review, section refs below) and owner decisions 2027-01-03 (architecture owner with veto tagged arch-ok; knob count becomes a failing gate; one lane per decision; dark/by_design rows enable or delete by one date; trip rule from the 2026-12-17 rule by replay plus one arm group; staged ladder stays on; measured runs use the product configuration; vendor reserve on pack plus stash gold). Review section 4.0 P-replay (the logged verdict is the old implementation, so no old code is kept) and Phase 0 step 3. rt.gateSeen is a log-dedup cache read as a decision input (V M6 7.5); the record must not depend on it. Prior cards, do not duplicate: TASK-75034 portalgate, TASK-75267 threatobs and the eight follow-on log-line cards listed under TASK-75278 fabletrack (each added one more line; this card completes the seam once). Knob freeze stays in force: no new knob, override or threshold unless the same change deletes one; the result gives counts before and after. No shadow, no switch between old and new path: the owner function and the deletion of the old path merge together. Proposed only: no code in this card's creation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Log record carries: the boss-start facts tuple (level, potions, portals, merc state, margin word, gate row) at every start or refusal
- [x] #2 The change replaces an existing lossy line instead of adding a parallel one; line-count of the touched log sites before and after in the result
- [ ] #3 Proven neutral: commands-only pair identical on a pairable row (dtpairrows) with the logging build against the base build
- [x] #4 No new knob, no behaviour change; go vet and go test -p 1 of the touched packages
<!-- AC:END -->
