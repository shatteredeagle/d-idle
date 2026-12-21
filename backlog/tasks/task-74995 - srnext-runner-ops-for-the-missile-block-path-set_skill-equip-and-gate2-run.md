---
id: TASK-74995
title: 'srnext: runner ops for the missile block path (set_skill, equip) and gate2 run'
status: Done
assignee:
  - live-agent
created_date: '2026-12-17T22:45:00Z'
labels:
  - docs
  - probe
  - lane-lab
dependencies: []
priority: medium
ordinal: 68986000
card: "srnext"
no_milestone: "owner order 2026-12-17"
branch: agent/sr-next
lane: now
epic: epic-scenariorunner
verified: offline
controls: "free: world-tier runner, same-binary pairs and controls per arm, conditions in docs/probes/sr-next.md"
owns:
  - "docs/probes/sr-next.md"
exclusive:
  - "fork-branch:scenario-runner"
contracts: []
result: "Runner ops set_skill and equip added and read back (fork 02536a4e3); bow path GO at Normal, Fire Bolt identical (docs/probes/sr-next.md), used by mbmissile TASK-74997. Not done and not carded: session-tier hero.difficulty, a seed sweep, call-site attribution of the missile hits (listed in the record). Closed by backlog cleanup 2026-12-20 (its one box ticked). World tier, not live, not an earned run."
evidence: "docs/probes/sr-next.md (commands, shas with ls-remote proof, digests); test_sr_p2_runner and test_sr_p2_json pass."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Follow-up to sr-gate.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 set_skill and equip read back; mb-missile base vs r4 verdict
<!-- AC:END -->
