---
id: TASK-75752
title: 'mercfill: d2dmerc fills the SoloPlay merc score fields from item stats'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-24T18:46:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies: []
priority: medium
ordinal: 69365000
card: "mercfill"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/mercfill
lane: next
verify: live
verified: U
owns:
  - "internal/d2dmerc/d2dmerc.go"
  - "internal/d2dmerc/d2dmerc_test.go"
exclusive: []
contracts: []
partial: true
partial_reason: "card only, nothing built yet"
result: "not started: card only"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator 2026-12-24 via lane-hero slmercparity (agent/slmercparity, merge first). Lane-hero's reading of the ids, to be verified V against the d2d stat table before use: EleDmg = stats 48-55 plus stat 57*125/512, SecDmgMin/Max = stats 23/24, AuraConviction = stat 151 skill 123, AuraMeditation = stat 151 skill 120, AuraFade = Treachery stat 201/2, Amplify/DecrepifyAttack = stat 195 skills 4238+4225 / 5583+5631, Amplify/DecrepifyStrike = stat 198 same skills, RunewordBase = socketed non-runeword base of a wanted runeword. Reference: DynamicTiers.js:7-114 at 6ce7462 (Kolbot-SoloPlay prior art). Lane note: internal/d2dmerc is the hero lane; the bot lane's pass-through is card mercjudge (internal/leveler/judge.go), which follows this card.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Every merc.Item field added by slmercparity (SecDmgMin/Max, IAS, AttackRating, CrushingBlow, OpenWounds, LifeLeech, FHR, Regen, Str, Dex, AllSkills, ResFire/ResLight/ResCold/ResPoison, EleDmg, AuraConviction/Meditation/Fade, Amplify/Decrepify Attack/Strike, RunewordBase) is filled from the worn item's stats; each stat id checked V against the d2d stat table, not copied from the brief
- [ ] #2 The four curse fields are zeroed when the hero is a Sorceress, Necromancer or Assassin (DynamicTiers.js:89); test for one such class and one other class
- [ ] #3 The card result says what is verified live and what is not; if itemreq.Item needs the same stats for the judge pass-through (card mercjudge), say so in the result
<!-- AC:END -->
