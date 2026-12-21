---
id: TASK-74660
title: 'uiskilltabs: the Builds skill trees use the game''s tab names'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-16T18:35:00Z'
updated_date: '2026-12-16T21:27:00Z'
labels:
  - watch
  - feature
  - lane-ui
milestone: m-19
dependencies:
  - TASK-74658
  - TASK-74659
priority: low
ordinal: 68891000
card: "uiskilltabs"
branch: agent/uiskilltabs
lane: next
verified: "offline"
owns:
  - "ui/lib/panels/builds.dart"
  - "ui/lib/state/panel_models.dart"
  - "ui/test"
exclusive: []
contracts: []
result: "merged, not verified live: Builds skill trees show trees[].name as heading and tab label, Tree N only when empty | Closed Done offline 2026-12-20 (bclean-verify8): offline class O (verify-matrix 2026-12-17): the flutter tests/goldens named in evidence are the acceptance; no wire or bot change"
evidence: "flutter test test/builds_test.dart (11 pass), flutter analyze clean, python3 -I ui/tools/wirecheck.py green | closing basis: offline class O; tests/commits as listed above, not re-run in the cleanup"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Depends on skilltabnames and skilltabapi. Build against a fixture marked with the api card id until they merge.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 builds.dart shows trees[].name (Combat Skills, ...) as the tree heading and tab label, 'Tree N' only when the name is empty; widget test; wirecheck green
<!-- AC:END -->
