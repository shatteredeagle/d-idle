---
id: TASK-75007
title: 'skillkey: a skill learned mid-game is usable on d2d without a pseudo key'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-18T00:03:00Z'
updated_date: '2026-12-18T00:45:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
milestone: m-17
dependencies: []
priority: medium
ordinal: 68989000
card: "skillkey"
branch: agent/skillkey
lane: next
verified: U
live_check: "earned Paladin or Sorceress row where a buff/summon skill is learned after prepare: success: bot.log shows the buff cast (e.g. aura/Static Field) after the learn without a pseudo hotkey"
owns:
  - "internal/combat/"
exclusive: []
contracts: []
result: "merged, not verified live. Behaviour reach: buffs, summons, curses, Nova, Static Field, traps and Corpse Explosion now fire for skills learned after prepare on d2d (Fighter.skillUsable: key, right skill, or cast-by-id backend). Attack skills were already cast by id (palzeal). Owns widened, approved by the coordinator 2026-12-17."
evidence: "go test -p 1 ./internal/combat on the worker host: TestMidGameSkillReachableByID (Sorceress Charged Bolt, Paladin Zeal)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: a skill the allocator learns mid-game has no pseudo key on d2d. Done when: key-gated paths accept it on a cast-by-id backend.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Buff, summon, curse, nova and static-field gates accept an unbound skill on a cast-by-id backend (d2d)
- [x] #2 Two-class test: Sorceress Charged Bolt and Paladin Zeal
- [ ] #3 Live check for lane-lab (earned run, writes after start: 0): per class, count casts by skill id in the minute lines and the first minute after a mid-game learn, before and after pin; the newly firing skills (buffs, summons, curses, Nova, Static Field, traps, Corpse Explosion) must show non-zero counts
<!-- AC:END -->
