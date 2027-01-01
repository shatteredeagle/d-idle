---
id: TASK-76309
title: 'srhash2: hash coverage, Monster stats/props, Missile::src, HitRecords blows (upstream PR, SR program)'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T19:45:00Z'
labels:
  - d2d
  - upstream-pr
  - lane-decomp
dependencies: []
priority: medium
ordinal: 69470000
card: "srhash2"
serves: "upstream"
no_milestone: "ScenarioRunner program 2027-01-02, decomp lane"
branch: agent/srhash2
lane: next
epic: epic-scenariorunner
verified: U
owns:
  - "docs/upstream/srhash2-pack.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Second of the hash_state chain; branch after srhash1 merges (stacking allowed by the owner). Plan: ~/.cache/tick/scenariorunner-plan-2027-01-02.md (owner approved 2027-01-02; SR PRs are outside the fidelity cap of 5; nothing posted without the owner's go per PR). Prior cards: pr4diff 75742, srr3levels 75116, epic 74968, sr-p6 74975, srdeaths.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Mutation test per field, fail-before and pass-after; inert fields named
- [ ] #2 Pack drafted in docs/upstream/<card>-pack.md, pr_guard clean, one claim, NOT posted
<!-- AC:END -->
