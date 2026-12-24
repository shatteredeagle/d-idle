---
id: TASK-75014
title: >-
  sorcattack: Sorceress casts Fire Bolt about half the time though Charged Bolt
  has the points
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-18T02:07:00Z'
updated_date: '2026-12-18T03:01:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
milestone: m-17
dependencies: []
priority: high
ordinal: 68994000
card: "sorcattack"
branch: agent/sorcattack
lane: next
verified: U
result: "Cause: the mana economy, not the loadout. fight.go calls resource.AttackChoice (rule lives in internal/resource, untouched) when mana is under economyManaPct 40 or under hostiles*castsPerMonster*cost; it then picks the CHEAPEST affordable cast, Fire Bolt (1 point, cost about 3) over Charged Bolt (cost rises with points). The journal dist is the distance at target acquisition, not at cast, so the 'Fire Bolt at dist 12+' reading was an artifact; the 'combat loadout profile=blizzard' line is a one-shot logged before the build was set (now logs again on a profile change). The loadout follows the build's profile (verified in code). The Paladin stale-one-shot remark is UNVERIFIED. Fix: profile data economy.keepPrimary (+belowClvl), default off = today; on for sorceress lightning and blizzard under clvl 26; resSkills hands the economy only the first affordable ready attack. Merged, not verified live; live check: an earned sorceress run, compare Charged Bolt vs Fire Bolt share of journal attack lines (was about 1:1 at clvl 5-14)."
evidence: "go vet + go test -p 1 ./internal/combat on the worker host (ok); TestKeepsPrimaryIsData, TestResSkillsKeepPrimary"
live_check: "earned Sorceress row clvl 6 to 12: count Charged Bolt vs Fire Bolt casts in bot.log; success: the primary named by the profile is cast most of the time unless mana is under economyManaPct"
owns:
  - "internal/combat/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Arm GS logs: Sorc 6131 Charged Bolt 3185 vs Fire Bolt 3107 although the profile order puts Charged Bolt first. Fire Bolt takes every engage at distance 12+ (Charged Bolt range 10, Fire Bolt 20).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Cause of the Fire Bolt share found from code and the GS logs and written in the card result
- [x] #2 Fix is data-first, two-class test (Sorceress plus one other), no skill literals in Go
- [x] #3 result says merged, not verified live; live check named
<!-- AC:END -->
