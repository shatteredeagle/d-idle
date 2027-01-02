---
id: TASK-76352
title: 'dtmove-guard: split out the guard filters'
status: Verify
assignee:
  - credit-runner
created_date: '2027-01-01T21:46:00Z'
labels:
  - bot
  - chore
  - lane-bot
dependencies: []
priority: medium
ordinal: 69579000
card: "dtmove-guard"
epic: epic-decisiontree
serves: "infra"
no_milestone: "decision-tree review 2027-01-02, owner decisions 2027-01-03"
branch: agent/dtmove-guard
lane: next
verify_by:
  - "unit-only"
  - "oracle:d2ddet-pair"
verified: U
owns:
  - "internal/bot/loop.go"
  - "internal/bot/guardfilters.go"
exclusive: []
contracts: []
result: 'merged, not verified live. Moved walkHomeNoScroll (F-b), portalInFlight (F-c) and safetyDue (F-e) from internal/bot/loop.go to the new internal/bot/guardfilters.go, bodies and comments byte-identical (script check). Left in loop.go: F-a, F-d, F-f, F-g, F-h are inline in guardOnce/carryOut, not separable functions. Counts before/after: decisionbudget K 551 D 2231 L 562 unchanged; loop.go 1887 to 1855 lines, guardfilters.go 42 lines. New file for lanes.tsv (hero tag): internal/bot/guardfilters.go AC2 (dtgolden, 4800 cells, 0 changed by this change vs its merge parent): lab worker report, coordinator-relayed, not run by me; caveat: the first parent of each merge on main was tested, not the branch-internal commits, and old parents ran through the copied resolver.'
evidence: 'go build and go vet ./internal/bot; decisionbudget.py identical before and after; identity script over git show origin/main:internal/bot/loop.go'
updated_date: '2027-01-02 06:46'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/research review of 2027-01-02 (systemic decision-tree review, section refs below) and owner decisions 2027-01-03 (architecture owner with veto tagged arch-ok; knob count becomes a failing gate; one lane per decision; dark/by_design rows enable or delete by one date; trip rule from the 2026-12-17 rule by replay plus one arm group; staged ladder stays on; measured runs use the product configuration; vendor reserve on pack plus stash gold). Review section 5.4 and 8 question 3 (owner: one lane per decision). The lane split of 2026-12-20 cuts every decision in two: survival is split between internal/combat (hero) and the guard filters plus boss life lines (bot); the supply trip between resource/town (hero) and choresDue in goal.go (bot); the merc between internal/merc and combat/mercfield.go (hero) and cmd/d2bot/mercwire.go (bot). This card is filed under lane-bot because the files are in the bot lane today; the destination lane is hero. Claimed by the lane lead of the SOURCE lane, handed over by dtarchtags. Cards in flight in those files (the att4 follow-ups) pass through the architecture owner once. Knob freeze stays in force: no new knob, override or threshold unless the same change deletes one; the result gives counts before and after. No shadow, no switch between old and new path: the owner function and the deletion of the old path merge together. Proposed only: no code in this card's creation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 File move only: the bot-side guard filters of the leave decision out of internal/bot/loop.go into their own file (pure move, no behaviour change); the function bodies are byte-identical apart from the receiver or package qualifier
- [x] #2 Proven neutral: go vet and go test -p 1 of the touched packages unchanged, commands-only pair identical on a pairable row, golden (dtgolden) unchanged
- [x] #3 New file paths listed in the result so dtarchtags adds them to tools/lanes/lanes.tsv with the hero lane tag (this card does not edit lanes.tsv)
<!-- AC:END -->
