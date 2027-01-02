---
id: TASK-76325
title: 'srconfirm: read-only confirming run of upstream runner tests on main 8b87ee27db (SR program)'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T19:57:00Z'
labels:
  - d2d
  - probe
  - lane-decomp
dependencies: []
priority: medium
ordinal: 69480000
card: "srconfirm"
serves: "upstream"
no_milestone: "ScenarioRunner program 2027-01-02, decomp lane"
branch: agent/srcards
lane: next
epic: epic-scenariorunner
verified: U
partial: true
partial_reason: "four runner tests not run: worker-host load stayed above 45 and game data path needed"
result: "partial: clock grep of his 1.5 table on 8b87ee27db found no miss (V); the four tests did NOT run (load above 45 for about 50 min; tests skip without D2_MPQ_DIR)"
evidence: "docs/probes/upstream-runner-confirm-2027-01-02.md, commit f03140b226"
controls: TODO
owns:
  - "docs/probes/upstream-runner-confirm-2027-01-02.md"
  - "backlog/tasks/task-76308 - srhash1-hash-coverage-quest-records.md"
  - "backlog/tasks/task-76309 - srhash2-hash-coverage-Monster-stats-props-Missile-src-HitRecords-blows-upstream-PR-SR-program.md"
  - "backlog/tasks/task-76312 - srhash3-hash-coverage-lay-fields-World-day-Player-members-config-header-upstream-PR-SR-program.md"
  - "backlog/tasks/task-76313 - srevents1-1.4-events-hit-miss-block-in-the-Event-variant-tick-order-upstream-PR-SR-program.md"
  - "backlog/tasks/task-76314 - srevents2-1.4-events-kill-and-death-upstream-PR-SR-program.md"
  - "backlog/tasks/task-76315 - srevents3-1.4-event-drop-upstream-PR-SR-program.md"
  - "backlog/tasks/task-76316 - srevents4-1.4-events-state-on-and-off-upstream-PR-SR-program.md"
  - "backlog/tasks/task-76323 - srdebuginv-inventory-of-devctl-debug-setters-vs-the-8-runner-ops-and-of-tests-_d2d.py-users-SR-program.md"
  - "backlog/tasks/task-76324 - pr4difflab-lab-card-for-lane-lab-game.exe-oracle-run-for-the-8-PR4-setup-ops-SR-program.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner go 2027-01-02, read-only. Probe doc f03140b226 has the clock grep; the tests did not run.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Clock grep of his 1.5 table done, no miss (V, in the probe doc)
- [ ] #2 Four runner tests run with PASS/FAIL, randomisation setting recorded (blocked: worker-host load above 45 and game data path D2_MPQ_DIR)
<!-- AC:END -->
