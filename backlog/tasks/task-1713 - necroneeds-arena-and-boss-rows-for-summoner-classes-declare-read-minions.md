---
id: TASK-1713
title: 'necroneeds: arena and boss rows for summoner classes declare read.minions'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-04T22:00:00Z'
labels:
  - bot
  - feature
milestone: m-6
dependencies: []
priority: medium
ordinal: 749000
card: "necroneeds"
branch: agent/necroready2
lane: later
verified: U
owns:
  - "cmd/d2scenario/bossarena.go"
  - "cmd/d2scenario/bossarena_test.go"
evidence: docs/research/necromancer-readiness-2026-12.md
result: "NOT DONE: the edit of cmd/d2scenario/bossarena.go (arenaNeeds: read.minions when the profile has a necro or minions block, decided from the profile) was refused by the permission layer because the brief says not to touch that file while palexp works on it. Written design: arenaParams.Needs filled in arenaBuild from leveler.TableCombat + combat.Profiles, scenario Needs. Blocks every Necromancer arena cell (blind census)."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: without the `read.minions` need the bot census is blind on d2d, the golem is recast every tick and Corpse Explosion never fires (V docs/probes/necro-summons-2026-12-01.md); arenaScenario writes no `needs` today. Done when: a class whose profile has a minion or necro block gets the need in generated arena rows. Source: docs/research/necromancer-readiness-2026-12.md section 4, card 4. Build-flexibility: decided from the profile block, not the class name.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 arenaScenario adds needs read.minions when the hero profile has a minions or necro block, and not for the Paladin or Sorceress (two-class test)
- [ ] #2 go test ./cmd/d2scenario -run BossArena -p 1 passes; d2scenario bossarena plan -class Necromancer prints the need in the plan once the tier card is merged
<!-- AC:END -->
