---
id: TASK-76320
title: 'srbook: ScenarioRunner bookkeeping text: epic rewrite, P6 closure, fkrunnerrebase decision, stale epic doc and issue draft (SR program)'
status: Done
assignee:
  - credit-runner
created_date: '2027-01-01T19:53:00Z'
labels:
  - d2d
  - research
  - lane-decomp
dependencies: []
priority: medium
ordinal: 69477000
card: "srbook"
serves: "upstream"
no_milestone: "ScenarioRunner program 2027-01-02, decomp lane"
branch: agent/srbook
lane: next
epic: epic-scenariorunner
verified: U
owns:
  - "docs/epics/epic-scenariorunner.md"
  - "docs/upstream/scenariorunner-issue-draft.md"
result: "Epic doc rewritten for the four merged PRs and the whole-runner-section bar; issue draft bannered partly superseded; coordinator text in the report. Docs only, no live run."
evidence: "git diff of the two docs; python3 tools/backlog/check.py clean"
exclusive: []
contracts: []
updated_date: '2027-01-01 21:31'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Also owns docs/upstream/scenariorunner-issue-draft.md. #1142 correction stays with the owner. Plan: ~/.cache/tick/scenariorunner-plan-2027-01-02.md (owner approved 2027-01-02; SR PRs are outside the fidelity cap of 5; nothing posted without the owner's go per PR). Prior cards: pr4diff 75742, srr3levels 75116, epic 74968, sr-p6 74975, srdeaths.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Epic doc and docs/upstream/scenariorunner-issue-draft.md updated for the four merged PRs and the new bar (his whole runner section)
- [x] #2 Coordinator-owned edits (epic 74968 scope and AC, sr-p6 74975 closure, fkrunnerrebase fold into srsession1) written as text in the report
<!-- AC:END -->
