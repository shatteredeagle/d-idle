---
id: TASK-25736
title: 'questnext: Journey says when the next quest unlocks'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-09T16:01:00Z'
updated_date: '2026-12-09T16:26:00Z'
labels:
  - watch
  - feature
  - lane-api
dependencies: []
priority: medium
ordinal: 25616000
card: "questnext"
no_milestone: "small UI card from a user request"
branch: agent/questnext
lane: next
ship: on
evidence: "go test -p 1 -count=1 ./internal/questboard ./internal/watch ok"
verified: offline
wireframe: n/a
result: "offline-verified: go test ./internal/questboard ./internal/watch ok 2026-12-20 (next and Journey text, fixtures Paladin and Sorceress); display only, ADR 0031 (synthetic proof replaces a user look)."
owns:
  - "internal/questboard/nextunlock.go"
  - "internal/questboard/nextunlock_test.go"
  - "internal/questboard/desk.go"
  - "internal/watch/web/panels/quest-board"
  - "internal/watch/questnext_test.go"
  - "internal/watch/questsapi_test.go"
  - "internal/watch/testdata/quests"
  - "internal/watch/testdata/questui"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 View.next names the nearest locked quest (level, prerequisite, act, all done), pure over quest data and hero state
- [x] #2 The Journey and strip empty state reads No quest available plus the next unlock, unchanged by mode or pause
- [x] #3 Goldens for level, prerequisite, act and all-done cases, two classes
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.

Backlog cleanup 2026-12-20 (bclean-verify5): Verify to Done (offline). offline-verified: go test ./internal/questboard ./internal/watch ok 2026-12-20 (next and Journey text, fixtures Paladin and Sorceress); display only, ADR 0031 (synthetic proof replaces a user look).
