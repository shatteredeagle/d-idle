---
id: TASK-76021
title: 'leakinc: M2: proposal doc: leakcheck incremental with full scan on rule change and nightly (owner decision, no implementation)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-27T21:14:00Z'
labels:
  - ops
  - research
  - lane-ops
dependencies: []
priority: low
ordinal: 69448000
card: "leakinc"
no_milestone: "owner GO 2026-12-27 via coordinator after the Fable CI review (docs/process/ci-timing-breakdown-2026-12-27.md, cifast-2026-12-27.md); not on the 0.1.11 tag path; workflow edits only as an owner-applied patch"
branch: agent/leakinc
lane: next
verified: U
evidence: "go build cmd/leakcheck; time leakcheck -mode fail full and -base origin/main under nice -n 19"
result: "proposal doc written, no implementation; one timing run (full 6m51 wall under load, 139 s CPU; -base 0.14 s); not verified live"
owns:
  - "docs/process/leakcheck-incremental-proposal-2026-12-27.md"
exclusive: []
contracts: []
updated_date: '2026-12-27 21:40'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Fable M2: leakcheck (90 s) could go incremental with full scan on rule change + nightly: medium risk, OWNER decision. Consumer: owner decision.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Short proposal doc (option, risk, what stays always-on, expected saving of the ~90 s leakcheck, how a rule change forces a full scan, the nightly full scan, last full scan before the public tree) V/U tagged; consumer: owner decision via the coordinator; no implementation
<!-- AC:END -->
