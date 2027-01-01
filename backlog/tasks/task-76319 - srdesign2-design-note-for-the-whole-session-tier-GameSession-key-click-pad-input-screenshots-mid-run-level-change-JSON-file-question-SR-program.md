---
id: TASK-76319
title: 'srdesign2: design note for the whole-session tier GameSession, key/click/pad input, screenshots, mid-run level change, JSON file question (SR program)'
status: Done
assignee:
  - credit-runner
created_date: '2027-01-01T19:52:00Z'
labels:
  - d2d
  - research
  - lane-decomp
dependencies: []
priority: medium
ordinal: 69476000
card: "srdesign2"
serves: "upstream"
no_milestone: "ScenarioRunner program 2027-01-02, decomp lane"
branch: agent/srdesign2
lane: next
epic: epic-scenariorunner
verified: U
owns:
  - "docs/upstream/sr-session-tier-design-DRAFT.md"
exclusive: []
contracts: []
result: "Design draft written (docs only, not verified live): fork AppSession, --scenario, socket adapter mapped onto WorldSession/Driver; slices srsession1-3, input, screenshots, level change, T5 hash cause (U), JSON question; issue text ready for owner approval, not posted."
evidence: "read-only: gh api on upstream tests/runner and apps/d2d; git show 5051ddd36, 63100bb9e in the fork checkout"
updated_date: '2027-01-01 21:37'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner 2027-01-02: offer the whole-session tier upstream (reverses the 12-27 private order for this tier). Fork proof branches to read: scenario-runner 5051ddd36 (private remote only), sr-sessiontick 63100bb9e, sr-r3-levels b7887427d. Fork work stays private until offered. Plan: ~/.cache/tick/scenariorunner-plan-2027-01-02.md (owner approved 2027-01-02; SR PRs are outside the fidelity cap of 5; nothing posted without the owner's go per PR). Prior cards: pr4diff 75742, srr3levels 75116, epic 74968, sr-p6 74975, srdeaths.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Draft maps fork AppSession, --scenario and the socket adapter onto his WorldSession/Driver, slices srsession1-3, input and screenshots, and the mid-run level-change path; V/U tagged
- [x] #2 Exact text ready for the owner to approve before anything is posted upstream (issue or discussion); never posted by the agent
<!-- AC:END -->
