---
id: TASK-76355
title: 'dtmove-mercwire: split out mercwire for hero'
status: Verify
assignee:
  - credit-runner
created_date: '2027-01-01T21:48:00Z'
labels:
  - bot
  - chore
  - lane-hero
dependencies: []
priority: medium
ordinal: 69582000
card: "dtmove-mercwire"
epic: epic-decisiontree
serves: "infra"
no_milestone: "decision-tree review 2027-01-02, owner decisions 2027-01-03"
branch: agent/dtmovemerc
lane: next
verify_by:
  - "unit-only"
  - "oracle:d2ddet-pair"
verified: U
owns:
  - "cmd/d2bot/mercwire.go"
  - "cmd/d2bot/mercdecide.go"
exclusive: []
contracts: []
partial: true
partial_reason: "AC2 ticked on lab evidence (coordinator-relayed); partial only for the stated caveat: the first parent of the merge was tested, not the branch-internal commits, and the old parents ran through the copied resolver"
result: "Pure move: 25 merc decision functions and 4 const groups from cmd/d2bot/mercwire.go to the new cmd/d2bot/mercdecide.go (605 lines; mercwire.go 1135 to 546). New path for dtarchtags (hero tag): cmd/d2bot/mercdecide.go. Not verified live; pair and dtgolden pending (lab). Lab results, coordinator-relayed, not run by me: neutral pair 3f75bdc5e0, commands-only, IDENTICAL on all 7 lines (barbdual 44173, det 10324); dt-golden parents proof (4800 cells / 192 tables): dtmovemerc tip 0 diff. CAVEAT (stated plainly): the first parent of each merge on main was tested, not the branch-internal commits, and the old parents ran through the copied resolver (internal/decide/thresholds exists only since dtgolden). AC2 ticked on that evidence."
evidence: "purity check: no line removed from mercwire.go that is not in mercdecide.go, only package/import/header added; gofmt -l empty; go vet ./cmd/d2bot clean; go test -short -p 1 -count=1 -v ./cmd/d2bot 501 PASS before and after, 0 FAIL; decisionbudget --strict ok K 551 D 2231 L 562 before and after"
updated_date: '2027-01-02 07:18'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/research review of 2027-01-02 (systemic decision-tree review, section refs below) and owner decisions 2027-01-03 (architecture owner with veto tagged arch-ok; knob count becomes a failing gate; one lane per decision; dark/by_design rows enable or delete by one date; trip rule from the 2026-12-17 rule by replay plus one arm group; staged ladder stays on; measured runs use the product configuration; vendor reserve on pack plus stash gold). Review section 5.4 and 8 question 3 (owner: one lane per decision). The lane split of 2026-12-20 cuts every decision in two: survival is split between internal/combat (hero) and the guard filters plus boss life lines (bot); the supply trip between resource/town (hero) and choresDue in goal.go (bot); the merc between internal/merc and combat/mercfield.go (hero) and cmd/d2bot/mercwire.go (bot). Claimed by the lane lead of the SOURCE lane, handed over by dtarchtags. Cards in flight in those files (the att4 follow-ups) pass through the architecture owner once. Knob freeze stays in force: no new knob, override or threshold unless the same change deletes one; the result gives counts before and after. No shadow, no switch between old and new path: the owner function and the deletion of the old path merge together. Proposed only: no code in this card's creation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 File move only: cmd/d2bot/mercwire.go becomes a hero-lane file; the decision functions are separated from the wiring if they are mixed (pure move); the function bodies are byte-identical apart from the receiver or package qualifier
- [x] #2 Proven neutral: go vet and go test -p 1 of the touched packages unchanged, commands-only pair identical on a pairable row, golden (dtgolden) unchanged
- [x] #3 New file paths listed in the result so dtarchtags adds them to tools/lanes/lanes.tsv with the hero lane tag (this card does not edit lanes.tsv)
<!-- AC:END -->
