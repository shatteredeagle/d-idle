---
id: TASK-76306
title: 'potionwalk: walk to the newest open act''s town to buy potions (wire town.PotionActFor; Act 2+ only)'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T19:38:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: low
ordinal: 69566000
card: "potionwalk"
serves: "player:potion-supply"
no_milestone: "proposed, after the Andariel gate"
branch: agent/churndocs
lane: next
verified: U
result: "not started: proposed card only, waits for the owner's Act 2 order"
partial: true
partial_reason: "proposed design card, no code; starts after the Andariel gate and the owner's Act 2 go"
owns:
  - "internal/bot/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From lane-hero potiontier2 (TASK-76296). town.PotionActFor (internal/town/potionact.go, hero lane, tested, pure) is called by nothing: chores buy in the town the hero stands in. Act 2+ vendors sell Healing, Act 1 only Minor. Wiring needs the walk (waypoint to that act's town and back), which is route planning and so the bot lane; the chore planner (hero) would ask for the shop act, goal/route (bot) does the walk. Before Andariel is dead only Act 1 is open so it changes nothing for the G1 cell and nothing for Act 1 play; it matters only for Act 2+ heroes, where the Freeze says Act 2 drills are regression only (no new Act 3-5 chains, no cheated Act 2 drills as progress), so do not start before the owner's Act 2 order. Proof plan: unit test of the walk decision with a fake reachable (two builds), then one Proving Ground scenario with Act 2 open and a Minor-only belt; an earned run later.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 design: who asks (chores, hero) and who walks (route, bot), card split if it crosses lanes
<!-- AC:END -->
