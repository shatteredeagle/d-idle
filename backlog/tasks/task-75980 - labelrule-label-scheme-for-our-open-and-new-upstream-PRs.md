---
id: TASK-75980
title: 'labelrule: label scheme for our open and new upstream PRs'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-27T18:31:00Z'
updated_date: '2026-12-27T18:32:00Z'
labels:
  - docs
  - chore
  - lane-decomp
dependencies: []
priority: medium
ordinal: 69441000
card: "labelrule"
no_milestone: "decomp lane docs card"
branch: agent/labelrule
lane: next
verified: U
owns:
  - "docs/contracts/upstream-pr.md"
  - "docs/process/upstream-pr-standard.md"
  - "docs/upstream/MAINTAINER-INDEX.md"
exclusive: []
contracts:
  - "docs/contracts/upstream-pr.md"
result: "Docs only: label scheme (trace/oracle/port/test, our open and new PRs, no backposting, never security-reviewed) in the contract standing go, the standard section 8 and the maintainer index. Not verified live (text change)."
evidence: "tools/preflight-local.sh last line in the branch report; git diff touches 3 docs + this card; Numbers tables untouched"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner go 2026-12-27 via coordinator. Text only. Coordinator sets allow-adr: true. Done when the three docs say it and preflight is clean.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 upstream-pr.md standing go covers labels (trace/oracle/port/test) on our open and new PRs only; no backposting; never security-reviewed; Numbers tables untouched
- [x] #2 upstream-pr-standard.md section 8 line no longer says agents never label
- [x] #3 MAINTAINER-INDEX.md carries the label rule in its open-PR section
<!-- AC:END -->
