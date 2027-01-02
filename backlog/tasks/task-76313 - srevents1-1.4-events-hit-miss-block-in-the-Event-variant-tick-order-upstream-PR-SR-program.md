---
id: TASK-76313
title: 'srevents1: 1.4 events hit, miss, block in the Event variant, tick order (upstream PR, SR program)'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T19:48:00Z'
labels:
  - d2d
  - upstream-pr
  - lane-decomp
dependencies: []
priority: medium
ordinal: 69472000
card: "srevents1"
serves: "upstream"
no_milestone: "ScenarioRunner program 2027-01-02, decomp lane"
branch: agent/srevents1
lane: next
epic: epic-scenariorunner
verified: U
owns:
  - "docs/upstream/srevents1-pack.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
First of the Event-variant chain srevents1->2->3->4 (his 1.4, docs/design/modding.md lines 113-119). Plan: ~/.cache/tick/scenariorunner-plan-2027-01-02.md (owner approved 2027-01-02; SR PRs are outside the fidelity cap of 5; nothing posted without the owner's go per PR). Prior cards: pr4diff 75742, srr3levels 75116, epic 74968, sr-p6 74975, srdeaths.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Fail-before: scenario with the act and a test asserting the event line fails on main; pass-after line present at the expected tick; test_runner_twice and _procs stay byte-equal
- [ ] #2 Pack drafted in docs/upstream/<card>-pack.md, pr_guard clean, one claim, NOT posted
<!-- AC:END -->
