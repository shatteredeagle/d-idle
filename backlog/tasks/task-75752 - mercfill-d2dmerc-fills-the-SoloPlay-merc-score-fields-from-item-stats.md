---
id: TASK-75752
title: 'mercfill: d2dmerc fills the SoloPlay merc score fields from item stats'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-24T18:46:00Z'
updated_date: '2026-12-24T19:58:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies: []
priority: medium
ordinal: 69365000
card: "mercfill"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/mercfill2
lane: next
verify: live
verified: U
owns:
  - "internal/d2dmerc/d2dmerc.go"
  - "internal/d2dmerc/d2dmerc_test.go"
exclusive: []
contracts: []
partial: true
partial_reason: "filler built and tested; no stat source in the dump yet, so not wired into FromResult"
result: "merged, not verified live. d2dmerc.FillScore(item, []Stat, class) fills every new merc.Item field from item stats (ids V against itemstatcost.txt/skills.txt of the lab tables), curse fields zeroed for Sorceress/Necromancer/Assassin (tested with Paladin and those three). NOT wired: the d2d dump carries no item stats for merc gear (V: dumpItemIn reads no stat list), so FromResult cannot call it; RunewordBase left false (wanted-runeword list is bot plan data, merc.Item has no quality/classid). The judge pass-through (card mercjudge) needs itemreq.Item to carry the stats."
evidence: "go test -p 1 ./internal/d2dmerc ./internal/merc; TestFillScore"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator 2026-12-24 via lane-hero slmercparity (agent/slmercparity, merge first). Lane-hero's reading of the ids, to be verified V against the d2d stat table before use: EleDmg = stats 48-55 plus stat 57*125/512, SecDmgMin/Max = stats 23/24, AuraConviction = stat 151 skill 123, AuraMeditation = stat 151 skill 120, AuraFade = Treachery stat 201/2, Amplify/DecrepifyAttack = stat 195 skills 4238+4225 / 5583+5631, Amplify/DecrepifyStrike = stat 198 same skills, RunewordBase = socketed non-runeword base of a wanted runeword. Reference: DynamicTiers.js:7-114 at 6ce7462 (Kolbot-SoloPlay prior art). Lane note: internal/d2dmerc is the hero lane; the bot lane's pass-through is card mercjudge (internal/leveler/judge.go), which follows this card.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Every merc.Item field added by slmercparity (SecDmgMin/Max, IAS, AttackRating, CrushingBlow, OpenWounds, LifeLeech, FHR, Regen, Str, Dex, AllSkills, ResFire/ResLight/ResCold/ResPoison, EleDmg, AuraConviction/Meditation/Fade, Amplify/Decrepify Attack/Strike, RunewordBase) is filled from the worn item's stats; each stat id checked V against the d2d stat table, not copied from the brief
- [x] #2 The four curse fields are zeroed when the hero is a Sorceress, Necromancer or Assassin (DynamicTiers.js:89); test for one such class and one other class
- [x] #3 The card result says what is verified live and what is not; if itemreq.Item needs the same stats for the judge pass-through (card mercjudge), say so in the result
<!-- AC:END -->
