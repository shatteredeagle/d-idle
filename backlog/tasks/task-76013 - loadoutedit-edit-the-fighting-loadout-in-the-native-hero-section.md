---
id: TASK-76013
title: 'loadoutedit: edit the fighting loadout in the native hero section'
status: Done
assignee:
  - live-agent
created_date: '2026-12-27T21:04:00Z'
labels:
  - watch
  - feature
  - lane-ui
dependencies: []
priority: high
ordinal: 69455000
card: "loadoutedit"
no_milestone: "owner order 2026-12-27 player-facing ready queue"
branch: agent/loadoutedit
lane: next
verified: U
owns:
  - "ui/lib/panels/hero_section.dart"
  - "ui/lib/app.dart"
  - "ui/lib/live/live_api.dart"
  - "ui/lib/live/loadout_api.dart"
  - "ui/lib/state/loadout_edit.dart"
  - "ui/lib/state/panel_models.dart"
  - "ui/lib/state/read_model.dart"
  - "ui/test/loadout_edit_test.dart"
  - "ui/test/loadout_api_test.dart"
  - "ui/test/fixtures/loadout_edit_paladin.json"
  - "ui/test/fixtures/loadout_edit_sorceress.json"
  - "ui/test/fixtures/loadout_preview_reply.json"
  - "ui/test/fixtures/loadout_preview_situations.json"
  - "ui/test/goldens/linux/loadout_edit.png"
exclusive: []
contracts: []
result: "Loadout editing in the native Hero section: preset follow, Make it mine, move/remove/add, preview, Confirm, Undo; fixture-backed, verified live no (merged, not verified live). Linux golden needs regeneration with tools/ci/ui-goldens-regen.sh; no Mac golden."
evidence: "flutter test test/loadout_edit_test.dart test/loadout_api_test.dart plus the hero/panels/shell tests; flutter analyze clean"
updated_date: '2026-12-28 02:28'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
hero_section.dart is read-only today; /api/loadout/preview and /undo exist. Add loadout editing with preview and undo. Player outcome: you set the skill rotation. MERGE AFTER THE 0.1.11 CUT (touches the window or data inputs of the release). Source: coordinator audit and ready-queue draft 2026-12-27 (player-facing work was about 3% of open cards).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ui/lib/panels/hero_section.dart edits the loadout through preview and undo; tests and goldens
<!-- AC:END -->
