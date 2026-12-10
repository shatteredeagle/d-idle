---
id: TASK-25713
title: 'clfix: release notes pick Unreleased plus newest section by name'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-09T03:04:00Z'
updated_date: '2026-12-10T13:37:00Z'
labels:
  - ops
  - bug
milestone: m-10
dependencies: []
priority: medium
ordinal: 25610000
card: "clfix"
branch: agent/clfix
lane: next
verified: U
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "packaging/release.sh"
exclusive: []
contracts: []
result: "release.sh now selects the Unreleased section plus the newest other section by heading, not by position; CHANGELOG.md untouched. Coordinator authorized for 0.1.6 tonight. Verified offline: release.sh --dry-run ci and didle-release-meta_test green; not live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 release.sh dry run green with 0.1.6 above Unreleased
<!-- AC:END -->
