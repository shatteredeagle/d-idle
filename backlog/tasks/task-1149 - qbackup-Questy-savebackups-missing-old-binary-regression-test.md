---
id: TASK-1149
title: 'qbackup: Questy savebackups missing (old binary), regression test'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-28T16:19:00Z'
updated_date: '2026-11-28T16:30:00Z'
labels:
  - bot
  - bug
milestone: m-16
dependencies: []
priority: medium
ordinal: 543000
card: "qbackup"
lane: next
owns:
  - "internal/savesafe/savesafe_test.go"
exclusive: []
contracts: []
result: "Cause is a deployment fact: Questy runs release 0.0.261128134819 built before savesafe merged (no savesafe strings in its binary; sorc releases 140322 and 143351 have them). Code verified offline with the Questy listing, not live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Test with Questy's listing passes
<!-- AC:END -->
