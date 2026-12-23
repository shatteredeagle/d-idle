---
id: TASK-75477
title: 'potiondrink2: potion-not-drunk RED in two earned Act 1 boss kills (Assassin 6226, Amazon 6210) with 15-19 hostiles near'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-23T01:41:00Z'
labels:
  - bot
  - bug
  - lane-bot
dependencies: []
priority: high
ordinal: 69258000
card: "potiondrink2"
no_milestone: "bug found by an earned lab run, belongs to the Act 1 earned-kill work"
branch: agent/potiondrink2b
lane: next
verified: U
partial: true
partial_reason: "AC3 is the lab lane earned rerun of seeds 6226 and 6210 on the fixed pin"
result: "merged, not verified live: root cause named (healAllowed waits a working potion out above potionEmergencyPct while the crowd outpaces it, fighter.go safety HealReady/drink/drinkIfDue), fix healLosing/healOK plus a true drinkSkipReason; AC3 rerun is lab's"
evidence: "go test -p 1 ./internal/combat (TestDrinkAllowedWhileWorkingAndLosing, Sorceress and Assassin, fails without the fix); logs SXAS6226 and SXAM6210 bot.log.zst"
owns:
  - "internal/bot/invariants.go"
  - "internal/combat/fighter.go"
  - "internal/combat/potioneffect_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: two fresh earned Act 1 heroes killed Andariel but went RED on the hard invariant potion-not-drunk, so neither counts as a clean row. Related: TASK-6200 invdrink (Done: counts only with a hostile near or seen within 5 s; both hits here have hostiles 15 and 19, so 6200's filter does not excuse them; its result already noted a real hit with hostiles=3 during a quest travel step that 'needs its own card') and TASK-4231 potionpause (Verify: loop pauses sleep the lockstep clock unguarded). Evidence (pin 69570a79bf, engine e882f88b, writes after start 0, bot knob bot.deathPauseResumeMin=30, logs ~/.cache/andyrecert/night-2026-12-18-L/<arm>/level*/out/*bot.log.zst, one hit per run): (1) Assassin 6226, 1729.6 vmin, 17:17:24, invariant line: life=19% line=75% beltHP=5 drank=190 for=8s hostiles=19 step='Quest: travelling (Go to Catacombs level 4)', clvl 12, deaths 3. Just before: guard logged 'potion: not drinking because no rule asks for a drink' at life 53% and 48%, then 'chose town-portal first' at 50%, then 'combat early portal skipped gate=cast-blocked life=19' and 'escape blocked guard=softcoreReflex final=drink-life adjacent=7 crowd=7'; a reflex healing drink only came at life 43 (after the invariant). Loop pause: none seen in the 60 log lines before the hit (not checked beyond that). (2) Amazon 6210, 2851.0 vmin, 19:53:02, invariant line: life=10% line=75% beltHP=5 drank=542 for=14s hostiles=15 step='Walking to Catacombs Level 2', clvl 17, deaths 3. Just before: repeated nav.trace stall legs (pos 71,169, 'nav: stuck'), then 'early portal skipped gate=cast-blocked life=10' and 'escape blocked softcoreReflex final=drink-life adjacent=12 crowd=12'. Loop pause: none seen in the 60 lines before. Pattern: belt has healing potions (beltHP=5), hostiles are adjacent in a crowd, the drink line is 75%, but the guard answers 'no rule asks for a drink' or prefers a town portal that is cast-blocked, and the hero sits 8-14 s under the line with no drink during a travel step (quest travel / walking). Done when: the cause is named (rule table gap in the guard for travel steps with a crowd, or 4231's root cause) and fixed, tested on two classes, and a rerun of seeds 6226 and 6210 on the fixed pin has zero potion-not-drunk hits.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 root cause named from the two logs, with the guard rule that says 'no rule asks for a drink' at life 48-53% under a 75% line
- [x] #2 fix with a unit test on two classes (default Sorceress and one other)
- [ ] #3 rerun of Assassin 6226 and Amazon 6210 on the fixed pin shows 0 potion-not-drunk hits
<!-- AC:END -->
