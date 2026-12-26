---
id: TASK-75916
title: >-
  doorlevers: door-bench variants leave-guard (leaveTime 1 + castGuardMode 2,
  one-off) and baregold-door (noPotionHomePct 70 + classSupply 1)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-26T16:50:00Z'
updated_date: '2026-12-26T17:42:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: high
ordinal: 69413000
card: "doorlevers"
no_milestone: "lab experiments E1 and E2 (coordinator and owner 2026-12-26)"
branch: agent/doorlevers
lane: next
verified: offline
result: "merged, not verified live: variants leave-guard and baregold-door added (Barbarian only, seed_block baseline, existing dark knobs); plan lists 30 jobs; Apply merges the knobs over trigger.knobs. The Barbarian template row came in by a local merge of agent/doorbarb (not yet on main); owns widened to the files that merge brings, they drop out when doorbarb lands."
evidence: "bash tools/provingground/doorbench_test.sh: all ok; bash tools/provingground/doorbench.sh plan --keys bar-earned-before-andariel-6807=Barbarian --variants baseline,leave-guard,baregold-door = 30 jobs"
owns:
  - "data/doorbench/variants.json"
  - "tools/provingground/doorbench_test.sh"
  - "tools/provingground/doorbench.py"
  - "tools/provingground/golden/setup-banked.tsv"
  - "tools/provingground/scenarios/doorbench.json"
  - "tools/provingground/scenarios/tiers.json"
  - "backlog/tasks/task-75894 - doorbarb-Barbarian-door-bench-template-row-doorbench.andariel.barbarian.baseline-for-the-regression-bisect.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Experiments E1/E2 approved 2026-12-26 (draft ~/.cache/tick/manifest-drafts-2026-12-26.md). Existing knobs only (lever freeze): combat.leaveTime, bot.castGuardMode, combat.noPotionHomePct, town.classSupply all exist and are declared dark.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 data/doorbench/variants.json has variants leave-guard (knobs combat.leaveTime=1, bot.castGuardMode=2; marked ONE-OFF in its note: owner exception, no default promotion, remove after) and baregold-door (combat.noPotionHomePct=70, town.classSupply=1), classes Barbarian, seed_block baseline; Apply accepts them; doorbench.sh plan --keys bar-earned-before-andariel-6807=Barbarian --variants baseline,leave-guard,baregold-door lists 30 jobs
- [x] #2 existing doorbench tests stay green; a test covers the two variants (plan output, knobs merged over trigger.knobs)
<!-- AC:END -->
