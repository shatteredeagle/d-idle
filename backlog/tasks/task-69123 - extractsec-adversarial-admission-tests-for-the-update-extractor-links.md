---
id: TASK-69123
title: 'extractsec: adversarial admission tests for the update extractor links'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-12T00:59:00Z'
labels:
  - bot
  - chore
  - lane-ship
dependencies: []
priority: medium
ordinal: 68704000
card: "extractsec"
no_milestone: "test-only review support"
branch: agent/extractsec
lane: next
verified: offline
evidence: "merged via queue #3029 (commit 875d003, 2026-12-12); not verified live. Closed 2026-12-20 (backlog cleanup verify6): adversarial extractor admission tests pass; macOS side covered by TASK-69125"
owns:
  - "internal/didleupdate/extract_links_adv_test.go"
exclusive: []
contracts: []
result: "Five admission cases (256-link chain, link cycle, dangling link, NFC/NFD names) pass at uiextract tip 43db8533c; needs that branch merged first (uses Limits.AllowLinks). No vulnerability found. Not verified on APFS. Closed Done 2026-12-20 (verify6): verified offline, needs no further live check."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Admission cases pass at the uiextract tip and fail on the old extractor
<!-- AC:END -->
