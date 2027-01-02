---
id: TASK-76353
title: 'dtmove-bosslife: split out the boss life lines'
status: Verify
assignee:
  - credit-runner
created_date: '2027-01-01T21:47:00Z'
labels:
  - bot
  - chore
  - lane-hero
dependencies: []
priority: medium
ordinal: 69580000
card: "dtmove-bosslife"
epic: epic-decisiontree
serves: "infra"
no_milestone: "decision-tree review 2027-01-02, owner decisions 2027-01-03"
branch: agent/dtmovelife
lane: next
verify_by:
  - "unit-only"
  - "oracle:d2ddet-pair"
verified: U
owns:
  - "internal/boss/run.go"
  - "internal/boss/survival.go"
  - "internal/boss/lifelines.go"
exclusive: []
contracts: []
partial: true
partial_reason: "AC2 ticked on lab evidence (coordinator-relayed); partial only for the stated caveat: the first parent of the merge was tested, not the branch-internal commits, and the old parents ran through the copied resolver"
result: "Pure move of runner.bossNearlyDead, retreat, escape, drink, drinkLine (79 lines) from internal/boss/run.go into the new internal/boss/lifelines.go; removed lines equal added lines; go vet + go test internal/boss pass, 242 PASS before and after; decisionbudget --strict ok K 551 D 2231 L 562 before and after. Not verified live. New path for lanes.tsv (hero tag): internal/boss/lifelines.go. Left behind: fight (chicken line at ~962 sits inside the mixed fight loop), approach (escape call inside walking logic), respond, passFatal, Script/Opts fields: mixed functions, bodies not split. Lab results, coordinator-relayed, not run by me: neutral pair 19b1addf6c vs its merge-base 74dc37e585, commands-only, IDENTICAL on all 7 lines (barbdual 44173 commands, det 10324; same-new, same-base, cross x2); boss.finish.andariel Paladin 11 on 19b1addf6c GREEN (exp-bossset-2: drink-life rule=life-line at life 24 (x5), 28, 29; one drink-life rule=chicken-line at life 17; 'combat early portal skipped gate=earlier-rule life=34 scrolls=6'; no staged town-portal in life 11-39); dt-golden parents proof (4800 cells / 192 tables): dtmovelife tip 0 diff. CAVEAT (stated plainly): the first parent of each merge on main was tested, not the branch-internal commits, and the old parents ran through the copied resolver (internal/decide/thresholds exists only since dtgolden). AC2 ticked on that evidence."
evidence: "go vet ./internal/boss; go test -p 1 -count=1 -v ./internal/boss | grep -c '^--- PASS' = 242 before and after; python3 -I tools/ci/decisionbudget.py --strict"
updated_date: '2027-01-02 07:04'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/research review of 2027-01-02 (systemic decision-tree review, section refs below) and owner decisions 2027-01-03 (architecture owner with veto tagged arch-ok; knob count becomes a failing gate; one lane per decision; dark/by_design rows enable or delete by one date; trip rule from the 2026-12-17 rule by replay plus one arm group; staged ladder stays on; measured runs use the product configuration; vendor reserve on pack plus stash gold). Review section 5.4 and 8 question 3 (owner: one lane per decision). The lane split of 2026-12-20 cuts every decision in two: survival is split between internal/combat (hero) and the guard filters plus boss life lines (bot); the supply trip between resource/town (hero) and choresDue in goal.go (bot); the merc between internal/merc and combat/mercfield.go (hero) and cmd/d2bot/mercwire.go (bot). Claimed by the lane lead of the SOURCE lane, handed over by dtarchtags. Cards in flight in those files (the att4 follow-ups) pass through the architecture owner once. Knob freeze stays in force: no new knob, override or threshold unless the same change deletes one; the result gives counts before and after. No shadow, no switch between old and new path: the owner function and the deletion of the old path merge together. Proposed only: no code in this card's creation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 File move only: the boss runner's life lines (chicken, escape, drink) into their own file (pure move); the function bodies are byte-identical apart from the receiver or package qualifier
- [x] #2 Proven neutral: go vet and go test -p 1 of the touched packages unchanged, commands-only pair identical on a pairable row, golden (dtgolden) unchanged
- [x] #3 New file paths listed in the result so dtarchtags adds them to tools/lanes/lanes.tsv with the hero lane tag (this card does not edit lanes.tsv)
<!-- AC:END -->
