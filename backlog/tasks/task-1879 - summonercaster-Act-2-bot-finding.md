---
id: TASK-1879
title: 'summonercaster: Summoner is a caster with no melee: check that the bot no longer treats him as a melee target'
status: To Do
assignee:
  - pro-runner
created_date: '2026-12-05T13:00:00Z'
updated_date: '2026-12-05T13:00:00Z'
labels:
  - bot
  - bot-fix
  - lane-core
dependencies: []
priority: low
ordinal: 739000
card: "summonercaster"
no_milestone: "from the Act 2 fidelity bot findings"
lane: next
owns:
  - "internal/data/monsters.go"
  - "internal/data/summoner_test.go"
exclusive: []
contracts: []
lane_note: "bclean-todo1 2026-12-20: kept To Do. Shooter() is derived from skill rows since monrange (internal/data/monsters.go linkMonsterShooters, V) but no test over the Summoner row exists (internal/data/summoner_test.go absent): AC 1 is a quick check that may close the card as stale."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The Summoner has isMelee empty and rangedtype empty (covmonai2 B1) and casts Fire Ball, Glacial Spike and Frost Nova; the kite and step-back rules assume monsters that walk. Since monrange (TASK-1732) Shooter() is derived from the skill rows, so this may already be closed: first add a test that the Summoner row reads as a shooter, close the card as stale if it does, and otherwise fix the data link. Duriel is melee only and never charges from the think (I), so distance kiting him is sound. Source: act2-monster-fidelity-d-bosses B6. Build flexibility: the fix is data (a row or field in the monster table, plan data or combat profile), never a monster name or class check in Go; unknown rows return an error that names the row; test against the default Sorceress and one other build.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A unit test over the real tables (skipped when absent) asserts Shooter() for the Summoner row; if true the result says stale
- [ ] #2 If false the shooter link is fixed from the skill rows, not a name check, tested for two builds
<!-- AC:END -->
