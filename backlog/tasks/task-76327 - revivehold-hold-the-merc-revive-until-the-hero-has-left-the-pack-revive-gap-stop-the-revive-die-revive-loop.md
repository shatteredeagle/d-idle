---
id: TASK-76327
title: 'revivehold: hold the merc revive until the hero has left the pack (revive gap), stop the revive-die-revive loop'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T20:08:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: low
ordinal: 69565000
card: "revivehold"
serves: "player:barbarian-g1"
no_milestone: "proposed from the att4 churn follow-up"
branch: agent/revivehold
lane: next
verified: U
result: "not started: proposed card only, waits for mercchurn and a later-clvl arm"
partial: true
partial_reason: "proposed design card, no code"
owns:
  - "internal/merc/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Proposed, no worker. Att4 churn follow-up (analysis file in the lane-bot cache, section Follow-up 2027-01-01). Merc deaths per wall min: Barbarian 0.38 (seed 129561: 28 died, 27 revived, 63 revives skipped for gold in 74 min), Paladin 1.8 (worst, 18 died in 10 min), Sorceress 0.07. Median s from revive to next death: Barbarian 22 (min 2.1), Paladin 8, Sorceress 368. Rogue class 271, level 3-11, no aura, last-seen life 100% before every death (bursts). Each revive costs 180-370 gold and re-arms mercDownLeave (internal/combat/mercfield.go:50, hero lane, being fixed by mercchurn TASK-76297). Fixing the portal stops the town churn but not the deaths. Idea (U design): a revive gap (min seconds since the last death) or hold the revive until the hero has left the pack / is in a quiet area; values in the class profile, two-build test. Prior cards: TASK-1083 mercgold, sleconrevive, mercbroke TASK-76279, mercchurn TASK-76297. Only internal/merc (ShouldWaitForMerc, farm.go:75, is the only merc code beyond the revive policy). Not before mercchurn merges and a later-clvl arm shows the deaths still matter.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 design: revive gap or hold rule, where its values live, proof plan (unit test with a fake clock, two builds, then a drill with a dead merc in a pack)
<!-- AC:END -->
