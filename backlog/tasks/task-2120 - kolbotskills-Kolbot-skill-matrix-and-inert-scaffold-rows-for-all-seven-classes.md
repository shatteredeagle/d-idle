---
id: TASK-2120
title: 'kolbotskills: Kolbot skill matrix and inert scaffold rows for all seven classes'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-05T18:00:00Z'
updated_date: '2026-12-05T18:00:00Z'
labels:
  - bot
  - feature
milestone: m-6
dependencies: []
priority: medium
ordinal: 744000
card: "kolbotskills"
branch: agent/skillscaffold
lane: next
ship: on
evidence: "go test -p 1 ./internal/combat ./internal/plandata ./internal/leveler ./internal/gclock ./internal/loadout ./internal/delivery ./internal/agency ./internal/power green; TestScaffoldRowsLeaveEveryExistingTableUnchanged golden proves no existing table plays differently; recast and curve tests failed first"
verified: offline
controls: "free: offline data and unit tests, no run was started and no measurement is claimed. 1 claim: none. 2 event: n/a. 3 hero: n/a. 4 gear: n/a. 5 seeds: none drawn. 6 code: agent/skillscaffold on origin/main 40976be2e. 7 clock: n/a. 8 judge: unit tests and the table golden. 9 can fail: tests failed first. 10 rule: owner request 2026-12-05."
result: "Matrix of 87 Kolbot skill rows over seven classes (24 SAME, 2 OURS BETTER, 18 REFINE, 20 SCAFFOLD, 20 MISSING, 3 N/A) in docs/research/kolbot-skill-matrix-2026-12-05.md with file and line cites, paraphrased (GPL). Scaffolded as inert data: eight new builds (barbarian whirlwind, amazon lightningfury, assassin martial, druid elemental, necromancer poisonmage, sorceress meteor and nova, paladin zealer) plus rows for unbought skills in existing non default builds. New mechanism: recast rows (Lightning Fury 10 s, Poison Nova 2 s), used only by the new builds. Refined and ON: Raise Skeleton and Raise Skeletal Mage count follows level below 4 then level/3+2. Nothing shipped dark; no existing table's play changed (golden). The Paladin aura flapping was already fixed by auraflap. Eleven follow up cards 2121 to 2131. Verified offline, not live; every Kolbot number stays U for 1.14d."
owns:
  - "internal/combat/classdata/profiles.json"
  - "internal/combat/classdata.go"
  - "internal/combat/fighter.go"
  - "internal/combat/minions.go"
  - "internal/combat/necro.go"
  - "internal/combat/recast.go"
  - "internal/combat/recast_test.go"
  - "internal/combat/summoncurve_test.go"
  - "internal/combat/kolbotskills_test.go"
  - "internal/combat/testdata/tablerotations.golden.txt"
  - "internal/combat/profileid_test.go"
  - "internal/combat/profileskills_test.go"
  - "docs/research/kolbot-skill-matrix-2026-12-05.md"
  - "backlog/tasks/task-2121 - kolbotbuffs-buff-recast-margin-best-armor-by-level-wear-check-absorb-threshold.md"
  - "backlog/tasks/task-2122 - kolbotsorccaps-capability-driver-flips-for-the-Sorceress-scaffold-Hydra-Thunder-Storm.md"
  - "backlog/tasks/task-2123 - kolbotsorcmeasure-arena-runs-Meteor-lead-Nova-immune-fallback-order-Static-Field-mana-guard.md"
  - "backlog/tasks/task-2124 - kolbotpaladin-doll-avoidance-Holy-Bolt-filter-travel-aura-Redemption-condition-Vengeance.md"
  - "backlog/tasks/task-2125 - kolbotbarbmarks-Howl-Battle-Cry-War-Cry-Taunt-Find-Item-Double-Throw-side-loop-decision.md"
  - "backlog/tasks/task-2126 - kolbotamazon-Plague-Javelin-strike-skills-Jab-trigger-Fend-decoy-census-Inner-Sight-and-Slow-Missiles.md"
  - "backlog/tasks/task-2127 - kolbotassassin-martial-arts-rules-Venom-Blade-Shield-Mind-Blast-Dragon-Flight-row.md"
  - "backlog/tasks/task-2128 - kolbotdruid-Volcano-Armageddon-Hurricane-drivers-vines-Tornado-jitter-animal-counts.md"
  - "backlog/tasks/task-2129 - kolbotnecro-scareable-test-curse-ladder-by-boss-kind-Corpse-Explosion-radius-army-rule-Bone-Prison.md"
  - "backlog/tasks/task-2130 - kolbotrecast-enable-recast-rows-on-poisonnova-and-javelin-behind-a-knob.md"
  - "backlog/tasks/task-2131 - kolbotranges-measure-real-reach-for-the-40-differing-skill-ranges.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner request 2026-12-05: look at how Kolbot uses skills and use it as a basis to scaffold the missing skills and refine the implemented ones. Skills only, all seven classes. Reads Kolbot and Kolbot SoloPlay (GPL, ideas and thresholds only), rates each skill against ours, scaffolds the missing ones as profile data and refines where Kolbot's rule is clearly better and low risk.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Skill matrix for all seven classes with cites and a class per row, in docs/research/kolbot-skill-matrix-2026-12-05.md
- [x] #2 Missing skills scaffolded as profile data, inert unless the hero owns the skill, proven by a golden over every plan table
- [x] #3 Refinements with tests that failed first on two builds or classes (recast rows, summon count curve)
- [x] #4 Follow up cards 2121 to 2131 written for everything not done
- [x] #5 No Kolbot code or table copied; cites and paraphrase only
<!-- AC:END -->
