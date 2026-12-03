---
id: TASK-1174
title: >-
  mgmtfix: instant lane keeps its capabilities after a town visit
  (ui.managementFast graduation prep)
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T00:21:00Z'
updated_date: '2026-11-29T00:47:00Z'
labels:
  - bot
  - bug
milestone: m-9
dependencies: []
priority: medium
ordinal: 558000
card: "mgmtfix"
lane: next
ship: on
evidence: "go test ./internal/invdesk -run FastLane: TestFastLaneEmptyCapReadIsNotCached, TestFastLaneFarKeepsCaps"
owns:
  - "internal/invdesk/instant.go"
  - "internal/invdesk/capflap_test.go"
  - "docs/process/management-fast-path.md"
exclusive: []
contracts: []
result: "capability flap fixed offline (Paladin, Sorceress); chest lane left as a design decision; not verified live"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Fix finding 1 of docs/probes/managementfast-synthetic-2026-11-28.md. Done when the tests pass.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 an empty or coded capability answer no longer closes the lane (tests, Paladin and Sorceress)
- [x] #2 chest-lane decision written in management-fast-path.md section 7
<!-- AC:END -->
