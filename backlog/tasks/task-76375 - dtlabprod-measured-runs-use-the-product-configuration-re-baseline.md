---
id: TASK-76375
title: 'dtlabprod: measured runs use the product configuration, re-baseline'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T22:01:00Z'
labels:
  - bot
  - chore
  - lane-lab
dependencies:
  - TASK-76345
  - TASK-76360
priority: medium
ordinal: 69602000
card: "dtlabprod"
epic: epic-decisiontree
serves: "infra"
no_milestone: "decision-tree review 2027-01-02, owner decisions 2027-01-03"
branch: agent/dtlabprod
lane: later
verify_by:
  - "live-arm"
  - "ops-run"
verified: U
owns:
  - "internal/bot/fakes_test.go"
  - "cmd/d2bot/"
  - "docs/probes/dt-labprod.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/research review of 2027-01-02 (systemic decision-tree review, section refs below) and owner decisions 2027-01-03 (architecture owner with veto tagged arch-ok; knob count becomes a failing gate; one lane per decision; dark/by_design rows enable or delete by one date; trip rule from the 2026-12-17 rule by replay plus one arm group; staged ladder stays on; measured runs use the product configuration; vendor reserve on pack plus stash gold). Owner decision 2027-01-03: measured runs use the product configuration (review 1.4 E and 8 question 7: a measured run certifies a configuration the product does not ship). Prior card: TASK-75149 retrycaplab (lab-only override of the boss retry cap). Accept that the G evidence shifts once. Knob freeze stays in force: no new knob, override or threshold unless the same change deletes one; the result gives counts before and after. No shadow, no switch between old and new path: the owner function and the deletion of the old path merge together. Proposed only: no code in this card's creation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 No knob whose default differs between lab and product: merc.auto (1 lab, 0 app), merc.revivePursePct (0 lab, 50 after unlock), resource.pointsDecisions and resource.gearDecisions (laid by a run marker) read the product value; quests.autoRetryNoCap lab-only arm default removed or made a product value
- [ ] #2 The 8 production-default overrides in the default test rig (newRig, fakes_test.go) removed or listed and each test that relied on one fixed; count 8 to 0
- [ ] #3 G rows re-baselined once after the change: new baseline recorded (dtbaseline method), the shift explained in the result; D counter and K before and after
<!-- AC:END -->
