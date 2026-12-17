---
id: TASK-37400
title: 'buildlint: a build lint test that rejects impossible builds in the plan data'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T18:00:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
card: "buildlint"
no_milestone: "class audits need a guard"
branch: agent/buildlint
lane: next
owns:
  - "internal/buildlint/"
  - "cmd/buildlint/"
  - "backlog/tasks/task-37400 - buildlint-build-lint-test-that-rejects-impossible-builds-in-the-plan-data.md"
exclusive:
contracts: []
result: "internal/buildlint checks every plan table of every class for skill point budget (B1), required level (B2), prerequisites (B3), skill exists/class/max 20 (B4), stat budget (B5), class default (B6) and references (B7); TestPlanDataHasNoNewViolations fails on any violation not in internal/buildlint/allowlist.json (and on stale entries). go run ./cmd/buildlint prints the table. Today: 0 violations in all 71 tables, so the allowlist is empty. No data file changed, effcfg --app --check bfaf8094fdc6. Not verified live (no game needed). Stat-minimum warnings for kit are not implemented (plan rows carry no kit)."
evidence: "merged to main, merge commit b2276a118 (board-close sweep 2026-12-17: status from the card and git, no new run)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: an impossible build (more skill points than exist, a skill below its required level, a missing prerequisite) must not merge. Done when: the lint test is green on main, any new violation fails it, rules have a bad fixture each for Sorceress and Paladin.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Rules B1 to B7 implemented over every build of every class, each with a bad fixture test
- [x] #2 go run ./cmd/buildlint prints the violation table, optional --class
- [x] #3 allowlist (entries with reason and card), new and stale entries fail the test
- [x] #4 no data file changed; effcfg --app --check bfaf8094fdc6
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: go test -p 1 ./internal/buildlint
- [x] #2 Checks clean: preflight-local
- [x] #3 No doc change needed
- [x] #4 result: line filled
- [x] #5 evidence: go run ./cmd/buildlint
- [x] #6 Live-check status stated: not verified live
<!-- DOD:END -->
