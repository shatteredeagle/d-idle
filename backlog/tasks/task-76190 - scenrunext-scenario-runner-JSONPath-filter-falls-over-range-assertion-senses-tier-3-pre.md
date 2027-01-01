---
id: TASK-76190
title: 'scenrunext: scenario runner JSONPath filter, falls-over-range assertion, senses tier 3 pre'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-30T14:30:00Z'
labels:
  - bot
  - feature
  - lane-lab
dependencies: []
priority: medium
ordinal: 69532000
card: "scenrunext"
serves: "infra"
no_milestone: "scenario runner epic TASK-74968"
branch: agent/scenrunext
lane: next
verified: U
evidence: 'go vet and go test -count=1 -p 1 ./internal/scenario (extend_test.go)'
result: 'done offline, not verified live: JSONPath filter units[target=true].lifePct (JSONPath, vaultseed.go), api_falls assertion (board.go: index, to_index, path, min), pre.senses {tier 1..4, codex[]} with SensesSeed.Seed writing the unlocks file (sensesseed.go). The d2scenario runner must call Pre.Senses.Seed(dir, profile, nil, nil) before the bot starts (cmd/ is not in owns); the 186 row is lane-bot.'
owns:
  - "internal/scenario/"
exclusive: []
contracts: []
updated_date: '2026-12-30 16:25'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Asked by lane-bot 2026-12-30: TASK-186 live check (docs/live-checks.md line 24) cannot be written as a scenario row until the runner expresses these three things. Done when a TASK-186 row runs.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 units[target=true].lifePct style filter in scenario asserts
- [x] #2 cross-poll assertion: value falls over a range of api_reply indices
- [x] #3 scenario pre can open senses tier 3 and seed the Codex
<!-- AC:END -->
