---
id: TASK-75469
title: 'bossready-ui: act meter and boss readiness line on the Live quest strip'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-22T23:26:00Z'
labels:
  - watch
  - feature
  - lane-ui
milestone: m-19
dependencies: []
priority: medium
ordinal: 69252000
card: "bossready-ui"
branch: agent/board-1223b
result: 'Live quest strip shows act meter and boss readiness line from bossReady, wired through QuestBoard.raw and LivePanel; meter only when absent. Not verified live; goldens not regenerated (Linux), AC3 open.'
partial: true
partial_reason: "card only, work not started; stays open after the board batch merges"
lane: parked
lane_note: "owner 2026-12-26 (popup): never closable by oracle or arm, left Verify; platform: reopen when the packaged-app and UI release checklist (docs/live-checks.md) schedules the live run on the lab Mac or Windows PC"
verified: U
verify: live
owns:
  - "ui/lib/panels/quest_strip.dart"
  - "ui/lib/panels/quests.dart"
  - "ui/test/quest_strip_act_test.dart"
  - "ui/lib/live/live_api.dart"
  - "ui/lib/panels/live.dart"
  - "ui/test/live_boss_ready_test.dart"
exclusive: []
contracts: []
evidence: 'flutter test live_boss_ready quest_strip_act live quests live_view realbot: 44 passed; flutter analyze clean'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: quests.dart:485 and :576 show 'Act N - why' with no number, so the path to the act boss is invisible (ux-review-2026-12-03 D2). Done when: the Live quest strip shows quests done of six for the act and a readiness line for the boss from the bossready-api field.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The Live quest strip shows an act meter (quests done of the act's total) ending in the boss
- [x] #2 A readiness line in player words shows the boss floor and the hero's gap from the bossready-api field; it degrades to the existing 'why' text when the field is absent
- [ ] #3 Widget test and goldens updated; tools/ci/ui-gates.sh passes
<!-- AC:END -->
