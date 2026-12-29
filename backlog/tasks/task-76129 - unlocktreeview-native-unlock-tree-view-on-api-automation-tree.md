---
id: TASK-76129
title: 'unlocktreeview: native unlock tree view on /api/automation/tree'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-29T05:01:00Z'
labels:
  - docs
  - feature
  - lane-ui
dependencies: []
priority: high
ordinal: 69507000
card: "unlocktreeview"
serves: "player:unlock-tree-view"
no_milestone: "ui lane card, follows uiunlocktree 76040"
branch: agent/unlocktreeview
lane: next
verified: U
owns:
  - "ui/lib/panels/unlock_tree.dart"
  - "ui/lib/state/unlock_tree_model.dart"
  - "ui/test"
  - "ui/lib/data/models.dart"
  - "ui/lib/panels/unlocks.dart"
  - "ui/lib/panels/section_bits.dart"
  - "ui/lib/app.dart"
  - "docs/ui-unlock-tree.md"
exclusive: []
contracts: []
result: "Built and widget-tested against fixtures; NOT verified live (no bot). Golden: Linux only, Mac pending."
evidence: "flutter test test/unlock_tree_test.dart (14 tests, one per node state, buy confirm, needsConfirm re-POST, entry points)"
updated_date: '2026-12-29 14:41'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Build per docs/ui-unlock-tree.md and docs/watch-api.md (GET /api/automation/tree, POST /api/automation/buy, POST /api/automation/switch). Done when the view renders from the tree wire.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Tabs per branch (automation, cap, view) with a node canvas: nodes by pos (auto-flow when absent), lines from prereq; states locked, available, owned, off, planned (teaser) drawn from data
- [x] #2 Detail pane: feat text and have of need, price, Buy with confirm (bot refusal why shown verbatim; needsConfirm asks gold vs ether and re-POSTs with currency), Switch for owned/off; cap steps never buyable
- [x] #3 Widget tests with a fixture for each state, and a golden; ui-gates and tools/preflight-local.sh clean
<!-- AC:END -->
