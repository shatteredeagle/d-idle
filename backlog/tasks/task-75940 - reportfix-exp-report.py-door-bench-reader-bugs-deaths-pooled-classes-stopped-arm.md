---
id: TASK-75940
title: 'reportfix: exp/report.py door-bench reader bugs (deaths, pooled classes, stopped arm)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-27T00:29:00Z'
labels:
  - ops
  - bug
  - lane-lab
dependencies: []
priority: medium
ordinal: 69422000
card: "reportfix"
no_milestone: "lab trust"
lane: next
verified: U
owns:
  - "tools/provingground/exp/report.py"
  - "tools/provingground/exp/report_test.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Found by the Fable trust-report review 2026-12-26 (docs/process/lab-trust-report.md section 10). report.py line 249: 'death' in stopped is true for every door run (stop rule boss_killed_or_death) so 'deaths 10' prints beside 'kills 10'; lines 225/227: groups are the variant only, so Paladin and Sorceress pool; lines 232-235: a folder with no rc and no results.json prints running forever, a stopped arm with results.json prints VOID; line 306/342: kill is the boss_killed assert, runner status disagrees on 18 stored runs. Done when the reader prints per class, per hero, one kill definition, and refuses to pool different bot_sha256.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 a door run is not counted as a death unless it died; Paladin and Sorceress are separate groups; a stopped arm prints as stopped, not running
- [ ] #2 kill is the runner verdict (status GREEN) and leveler-kill VOID is its own printed class
<!-- AC:END -->
