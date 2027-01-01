---
id: TASK-75345
title: 'forkcad: fork-sync cadence rules 1 and 2 become every 5 days, hard cap 7'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-22T05:12:00Z'
updated_date: '2026-12-22T05:24:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69210000
card: "forkcad"
no_milestone: "coordinator decision 2026-12-22 after the 20261221 round numbers"
branch: agent/forkcards
lane: next
verified: U
result: "doc change applied in card provedocs (fork-sync-cadence.md rules 1, 2, 4, 6: every 5 days, hard cap 7); docs only, not verified live"
partial: true
partial_reason: "filed for the commons/ops lane to do; boxes tick when that lane lands the change"
owns:
  - "docs/process/fork-sync-cadence.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: round 20261221 (13-day base) had 5 conflict files and cost about 3.5 h, mostly fixed verify/oracle time; coordinator set the cadence: a round every 5 days, hard cap 7, earlier when upstream merges one of our PRs or the forecast goes expensive. Done when: rules 1 and 2 say it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 rules 1 and 2 of fork-sync-cadence.md state 5 days, hard cap 7, earlier triggers
<!-- AC:END -->
