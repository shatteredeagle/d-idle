---
id: TASK-76308
title: 'srhash1: hash coverage, the 22 other quest records (upstream PR, SR program)'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T19:44:00Z'
labels:
  - d2d
  - upstream-pr
  - lane-decomp
dependencies: []
priority: medium
ordinal: 69469000
card: "srhash1"
serves: "upstream"
no_milestone: "ScenarioRunner program 2027-01-02, decomp lane"
branch: agent/srhash1
lane: next
epic: epic-scenariorunner
verified: U
owns:
  - "docs/upstream/srhash1-pack.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
First of the serial hash_state chain srhash1->2->3 (same function). Fork precedent: sr-p3-hash, 548 mutation cases, sr-p3b-hashfix 'Left' list. Plan: ~/.cache/tick/scenariorunner-plan-2027-01-02.md (owner approved 2027-01-02; SR PRs are outside the fidelity cap of 5; nothing posted without the owner's go per PR). Prior cards: pr4diff 75742, srr3levels 75116, epic 74968, sr-p6 74975, srdeaths.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Mutation test per field: fail-before (hash unchanged when the field changes), pass-after (hash changes); inert or recomputed fields listed with the reason
- [ ] #2 Pack drafted in docs/upstream/<card>-pack.md, pr_guard clean, one claim, NOT posted
<!-- AC:END -->
