---
id: TASK-76013
title: 'loadoutedit: edit the fighting loadout in the native hero section'
status: Proposed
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
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
hero_section.dart is read-only today; /api/loadout/preview and /undo exist. Add loadout editing with preview and undo. Player outcome: you set the skill rotation. MERGE AFTER THE 0.1.11 CUT (touches the window or data inputs of the release). Source: coordinator audit and ready-queue draft 2026-12-27 (player-facing work was about 3% of open cards).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 ui/lib/panels/hero_section.dart edits the loadout through preview and undo; tests and goldens
<!-- AC:END -->
