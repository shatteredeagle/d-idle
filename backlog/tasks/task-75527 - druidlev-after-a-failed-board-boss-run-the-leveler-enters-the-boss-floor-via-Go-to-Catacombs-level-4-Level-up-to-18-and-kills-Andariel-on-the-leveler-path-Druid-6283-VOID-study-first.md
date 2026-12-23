---
id: TASK-75527
title: 'druidlev: after a failed board boss run the leveler enters the boss floor via ''Go to Catacombs level 4 / Level up to 18'' and kills Andariel on the leveler path (Druid 6283 VOID); study first'
status: "Done"
assignee:
  - live-agent
created_date: '2026-12-23T09:54:00Z'
labels:
  - bot
  - research
  - lane-bot
dependencies: []
priority: medium
ordinal: 69290000
card: "druidlev"
no_milestone: "study of a VOID in an earned lab run, sibling of amazonboss"
branch: "agent/board-1223c"
lane: next
verified: "offline"
result: "study done by the sibling card druidlevstudy (TASK-75528, merged): docs/probes/druidlev-cause-2026-12-23.md names why the board run retreated (3 potions spent by the 75 percent drink line in 44 s, staging portal skipped with one scroll, crowd-retreat) and how the leveler reached the boss floor (stale standing portal after a walk home), with ranked fix cards in section 7; no code edited, not verified live"
owns:
  - "docs/probes/druidlev-cause-2026-12-23.md"
exclusive: []
contracts: []
evidence: "docs/probes/druidlev-cause-2026-12-23.md (merge agent/druidlevstudy; streamed zstdcat of the Druid 6283 bot log, file:line in the doc); card text agent/druidleveler merged as study card"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Druid earned row level.fresh-andariel-dru-b seed 6283 (pin main 7641ac7689, engine e882f88b, writes after start 0, 1080.6 vmin) ended VOID: Andariel killed by the leveler plain clear (path=leveler), not a board run. The pin already had returnfieldwalk (5c08489f61): 38 'back to field: walk refused too_weak, not taking the portal' lines (area 10 Underground Passage Level 1) all earlier in the run, so that fix is not the cause here. Sequence (log ~/.cache/andyrecert/night-2026-12-23-R/SXDR6283/level*/out/*bot.log.zst): one board boss run on Andariel of 44 s (bossMaxLife 1024, notes 'staging portal skipped (one cast left)', class=behaviour cause=misfire detail=retreat); safety decision town-portal at life 124/169, then 'potion: not drinking because chose crowd-retreat first life=47% belt=hp=0 mp=4', crowd-retreat with 15 hostiles; afterwards the quest board loops 'Quest: fighting (Level up to 18)' / 'Quest: travelling (Go to Catacombs level 4)', town trips for '[0 healing potions]', then 'Entered Catacombs Level 4', 'Fighting in Catacombs Level 4' and 'combat kill monster=Andariel boss=true path=leveler last_skill=Firestorm'. Same shape as the Amazon 6210 rerun (card TASK-75511 amazonboss): board run retreats, a later leveler fight kills Andariel. Questions (study, U today): (1) why does the board boss run retreat after one 44 s run with belt hp=0 and 15 hostiles (potion supply at the gate: the act gate said risky/short of potions); (2) should the level-up quest step 'Go to Catacombs level 4' send the leveler onto the boss floor right after a failed board run; (3) keep the VOID judge as is. Done when: docs/probes/druidlev-cause-2026-12-23.md names the causes with file reads and proposes cards; no code change in this card.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 study doc names why the board run retreated (potions/crowd) with log evidence
- [x] #2 study doc answers whether the level-up step should enter the boss floor after a failed board run, with a card proposal
<!-- AC:END -->
