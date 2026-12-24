---
id: TASK-2121
title: 'kolbotbuffs: buff recast margin, best armor by level, wear check, absorb threshold'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-05T18:00:00Z'
labels:
  - bot
  - feature
  - lane-hero
milestone: m-6
dependencies: []
priority: medium
ordinal: 745000
card: "kolbotbuffs"
branch: agent/kolbotbuffs
lane: next
ship: on
verified: U
partial: true
partial_reason: "AC2 AC4 AC5 not built"
result: "merged, not verified live. AC1 and AC3 done: SkillRow.MarginPct (percent of the real duration, Kolbot Precast.js:47-50 is 25) beside MarginSec, buffLimitRow; no shipped row uses it, so uptime is unchanged and no dark knob is needed. AC2 (armor by skill level), AC4 (Bone Armor absorb stat), AC5 (arena pair) are open."
evidence: "internal/combat/skillrows_test.go TestBuffMarginRowLimits (Barbarian shipped row, Sorceress and Paladin-style rows), TestBuffMarginRow; go test -p 1 ./internal/combat"
owns:
  - "internal/combat/upkeep.go"
  - "internal/combat/upkeep_test.go"
  - "internal/combat/skillrows.go"
  - "internal/combat/skillrows_test.go"
  - "internal/combat/necro.go"
exclusive: []
contracts: []
lane_note: "bclean-todo1 2026-12-20: kept To Do (partial; AC 3 merged). Cited as Act 1 Barbarian candidate 6 in docs/probes/act1-ready-barbarian-2026-12-20.md (SL precasts Taunt, Howl, Battle Cry from clvl 12); Kolbot precast rules are what SoloLeveling runs. AC 4 (Bone Armor absorb) serves the Necromancer."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Kolbot recasts a precast buff when its state is gone or under 25 percent of the duration remains (Precast.js:47-50), chooses the cold armor with the most hard points (Skill.js:171-179), casts Holy Shield only with a shield worn (Precast.js:523-539), recasts Bone Armor under 75 percent of its absorb stat (Precast.js:509-514) and casts from the weapon swap slot with the best plus skills (Precast.js:177-212). Ours rebuffs on a lost state with real durations. Matrix rows: docs/research/kolbot-skill-matrix-2026-12-05.md section 4. Done when the criteria are ticked.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Recast margin as profile data per buff with a source tag, default today's behaviour; tests on two classes fail first
- [ ] #2 Armor and aura groups can pick by skill level, not only list order
- [x] #3 Holy Shield wear check as a precondition row
- [ ] #4 Bone Armor absorb threshold needs a stat read: card says the stat id is verified or leaves it open
- [ ] #5 Anything that changes uptime ships dark behind a knob with a data/darklaunch row; arena pair before enabling
<!-- AC:END -->
