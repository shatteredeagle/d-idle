---
id: TASK-76314
title: 'srevents2: 1.4 events kill and death (upstream PR, SR program)'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T19:49:00Z'
labels:
  - d2d
  - upstream-pr
  - lane-decomp
dependencies: []
priority: medium
ordinal: 69473000
card: "srevents2"
serves: "upstream"
no_milestone: "ScenarioRunner program 2027-01-02, decomp lane"
branch: agent/srevents2
lane: next
epic: epic-scenariorunner
verified: U
owns:
  - "docs/upstream/srevents2-pack.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Second of the Event chain; after srevents1. Plan: ~/.cache/tick/scenariorunner-plan-2027-01-02.md (owner approved 2027-01-02; SR PRs are outside the fidelity cap of 5; nothing posted without the owner's go per PR). Prior cards: pr4diff 75742, srr3levels 75116, epic 74968, sr-p6 74975, srdeaths.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Fail-before/pass-after as srevents1; tick order; determinism tests stay equal
- [ ] #2 Pack drafted in docs/upstream/<card>-pack.md, pr_guard clean, one claim, NOT posted
<!-- AC:END -->
