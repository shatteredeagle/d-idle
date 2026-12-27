---
id: TASK-76022
title: 'redclass: M6: proposal doc: class-scoped red hold (a red in test/crossbuild/test-windows should not hold docs-class or ui-only queue items)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-27T21:15:00Z'
labels:
  - ops
  - research
  - lane-ops
dependencies: []
priority: low
ordinal: 69448000
card: "redclass"
no_milestone: "owner GO 2026-12-27 via coordinator after the Fable CI review (docs/process/ci-timing-breakdown-2026-12-27.md, cifast-2026-12-27.md); not on the 0.1.11 tag path; workflow edits only as an owner-applied patch"
branch: agent/redclass
lane: next
verified: U
result: "Proposal doc written (docs/process/red-class-hold-proposal-2026-12-27.md); options A/B/C, recommendation B narrowly, owner decision named. Read from the ops repo code, offline; not verified live."
evidence: "mergeq.py ci_state/red_hold read; ci-timing-breakdown numbers; tools/preflight-local.sh"
owns:
  - "docs/process/red-class-hold-proposal-2026-12-27.md"
exclusive: []
contracts: []
updated_date: '2026-12-27 21:29'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Fable M6: red_hold holds everything today (V); owner decision. Consumer: owner decision.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Short proposal doc (option, risk, what stays always-on) read from red_hold in the ops repo (tools/mergeq.py / merge.sh): how it holds everything today (V with file:line), the class split proposed (docs-class, ui-only, Go), failure scenarios (a docs merge on a red that breaks leakcheck), numbers from the cibreak doc; consumer: owner decision via the coordinator; no implementation
<!-- AC:END -->
