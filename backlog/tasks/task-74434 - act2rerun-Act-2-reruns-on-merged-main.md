---
id: TASK-74434
title: 'act2rerun: Act 2 reruns on merged main'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-14T01:59:00Z'
labels:
  - bot
  - probe
  - lane-bot
  - merged-not-verified
milestone: m-16
dependencies: []
priority: medium
ordinal: 68755000
card: "act2rerun"
branch: agent/act2-rerun
lane: next
verified: live
controls: "free: CHEATED mechanics drill on stand-in heroes, results in docs/probes/act2-rerun-2026-12-14.md; not progress evidence"
evidence: "docs/probes/act2-rerun-2026-12-14.md ; earlier: docs/probes/act2-rerun-2026-12-14.md"
owns:
  - "docs/probes/act2-rerun-2026-12-14.md"
  - "internal/bot/plan_farmband.go"
  - "internal/bot/plan_gate.go"
  - "internal/bot/goal.go"
  - "internal/bot/plan_gate_test.go"
  - "tools/provingground/scenarios/labstat.json"
  - "tools/provingground/scenarios/act2rerun.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-banked.tsv"
  - "tools/provingground/golden/setup-played.tsv"
exclusive: []
contracts: []
result: "Sorceress Act 2 rows GREEN except merc.standin (row design) and shaft.stepexec (RED 0/3: Maggot Lair 62/63 nav pocket bounce loop, not fixed); Paladin shaft 3/3 GREEN; farm gate log line added, labstat.sanctuary rows GREEN incl. Duriel untouched. Not verified live: Mephisto farm, assemble and cain Sorceress rows. CHEATED setups, mechanics only. | Cleanup 2026-12-20 (bclean-verify7): rerun results are the deliverable (probe doc written), CHEATED lab drills (SETUP writes), mechanics evidence only, not progress evidence (owner rule c); the Maggot RED was fixed by TASK-74438 and the gate rows are GREEN | Cleanup 2026-12-20 (bclean-verify7): rerun results are the deliverable (probe doc written), CHEATED lab drills (SETUP writes), mechanics evidence only, not progress evidence (owner rule c); the Maggot RED was fixed by TASK-74438 and the gate rows are GREEN"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Results table in the probe doc
- [x] #2 Sanctuary gate probe asserts the farm gate line
<!-- AC:END -->
