---
id: TASK-75988
title: 'macgates-hosted: record the arm64 assertion, pods and UI gates on the hosted macos-15 build from one dry_run (after the cut)'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-27T18:57:00Z'
labels:
  - ops
  - probe
  - lane-ops
dependencies: []
priority: low
ordinal: 69445000
card: "macgates"
no_milestone: "one-package follow-up of TASK-75982 (docs/process/one-package-scope-2026-12-27.md section 6); owner approved filing 2026-12-27"
branch: agent/macgates
lane: next
verified: U
controls: TODO
owns:
  - "docs/probes/mac-hosted-ui-gates-2026-12-27.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Section 6 card H. Depends on card E (not filed yet: the hosted workflow change plus cache); runs together with E's dry run after the 0.1.11 cut. Dry run only, no tag. The owner dispatches the dry run.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A note under docs/probes/ records the hosted macos-15 dry_run: arm64 assertion, pods, UI gates, ui-mac wall time and whether mac's 20 minute wait held; every claim V or U
<!-- AC:END -->
