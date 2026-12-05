---
id: TASK-1870
title: 'act2matrix: Act 2 fidelity matrix rows, combined chart, open items, night plan, bot cards'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-05T13:00:00Z'
updated_date: '2026-12-05T13:00:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 735500
card: "act2matrix"
no_milestone: "docs follow-up of monfid2a to monfid2d"
branch: agent/act2matrix
lane: next
verified: U
owns:
  - "docs/research/fidelity-matrix.md"
  - "docs/research/data/fidelity-chart-act1-2.json"
  - "docs/research/fidelity-open-items-2026-12-05.md"
  - "tools/research/build_fidelity_chart.py"
  - "tools/research/check_fidelity_chart.py"
  - "backlog/tasks/task-1871 - durielhp-Duriel-life-is-3-995-in-the-unit-the-Normal-script-says-4-757-HP-percent-column.md"
  - "backlog/tasks/task-1872 - act2threat-Act-2-runners-and-shooter-peak-runnerAIs-lists-Act-1-AIs-only-ShooterPeak-reads-percent-columns.md"
  - "backlog/tasks/task-1873 - act2xp-areaxp-rows-for-Valley-of-Snakes-Harem-2-Palace-Cellar-1-to-3-and-Duriel-s-Lair.md"
  - "backlog/tasks/task-1874 - elsidedmg-Incoming-damage-model-and-watches-ignore-El-side-parts-mana-drain-and-stamina-drain.md"
  - "backlog/tasks/task-1875 - act2targets-killFirstNames-and-buried-maggots-Act-2-raisers-and-Sand-Maggots-are-not-modelled.md"
  - "backlog/tasks/task-1876 - durielaura-Duriel-ColdAura-step-away-uses-a-life-percent-and-radius-7-the-aura-is-on-from-the-first-think.md"
  - "backlog/tasks/task-1877 - mercboss-Merc-gates-count-a-living-merc-as-one-flat-level-game.exe-halves-its-damage-on-boss-rows.md"
  - "backlog/tasks/task-1878 - bossimmune-Superunique-immunities-Coldworm-Fangskin-may-not-be-detected-AffixResists-uses-a-different-rule-than-the-game.md"
  - "backlog/tasks/task-1879 - summonercaster-Summoner-is-a-caster-with-no-melee-check-that-the-bot-no-longer-treats-him-as-a-melee-target.md"
evidence: "python3 -I tools/research/check_fidelity_chart.py; python3 -I tools/research/check_act1_chart.py"
result: "docs and tooling only, nothing run live and no emulator job. fidelity-matrix: Act 2 updates to MA01, MA04 to MA06, MA08 to MA10, MA12, MA13, ME05 and new cross-act rows MA18 to MA24 and ME07 (El mana and stamina drain and the El side part roll are one row each across Acts 1 and 2). Combined chart data of 85 families (35 MATCH, 6 DEVIATES, 44 UNTESTED; five distinct deviations) with per-group weights, built by tools/research/build_fidelity_chart.py and checked by tools/research/check_fidelity_chart.py. docs/research/fidelity-open-items-2026-12-05.md: ranked open items of both acts, the bot findings of all five audits against their cards, and the night plan. Nine To Do bot cards created (1871 to 1879). Matrix totals tables not recounted."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Consumer: TASK-1871 to TASK-1879 (bot cards) and the night run of docs/research/fidelity-open-items-2026-12-05.md. Why: the four Act 2 monster audits (monfid2a to monfid2d) each proposed matrix text, chart data, bot findings and a night run. Done when: the matrix carries one set of cross-act rows, one combined validated chart, one ranked open-items list with the bot findings tied to cards, and a night plan for the emulator differentials.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 fidelity-matrix Act 2 rows merged across parts and acts (no duplicate El rows)
- [x] #2 combined chart JSON validated by tools/research/check_fidelity_chart.py, old Act 1 checker still passes
- [x] #3 open-items doc with the ranked deviations, the bot findings table and the night plan
- [x] #4 To Do cards created for the bot findings that had none (1871 to 1879)
<!-- AC:END -->
