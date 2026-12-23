---
id: TASK-75554
title: >-
  decomp5: decomp lane upstream PR cap 3 -> 5, keep pulling, automatic
  CodeRabbit handling
status: Done
assignee:
  - credit-runner
created_date: '2026-12-23T14:24:00Z'
updated_date: '2026-12-23T14:58:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69304000
card: "decomp5"
no_milestone: "owner decision relayed by the coordinator, doc change only"
branch: agent/decomp5
lane: next
verified: U
allow-adr: true
result: 'cap 5 and the free-cycles and CodeRabbit rules written into AGENTS.md, the upstream-pr contract, the decomp lane file and decisions.md; docs only, not verified live'
evidence: 'tools/preflight-local.sh, python3 -I tools/backlog/check.py'
owns:
  - "AGENTS.md"
  - "docs/decisions.md"
  - "docs/contracts/upstream-pr.md"
  - "lanes/decomp/CLAUDE.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision 2026-12-23. Done when the docs say 5.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Cap 5 in AGENTS.md, upstream-pr contract, decomp lane file; decisions.md line dated 2026-12-23; lane file has Free cycles and CodeRabbit paragraph
<!-- AC:END -->
