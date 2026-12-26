---
id: TASK-75473
title: 'notifyui: Settings switch per notify event'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-22T23:36:00Z'
labels:
  - watch
  - feature
  - lane-ui
milestone: m-19
dependencies: []
priority: medium
ordinal: 69256000
card: "notifyui"
branch: agent/board-1223b
partial: true
partial_reason: "card only, work not started; stays open after the board batch merges"
result: "Settings > Notifications: one switch per notify event on GET/POST /api/notify, default on, calm not-available on 503/404, revert on failed POST; widget tests pass; goldens NOT regenerated (Linux; lab Mac card 74523) and ui-gates not run, so AC2 stays open. Not verified live: no real bot serves the route yet."
lane: parked
lane_note: "owner 2026-12-26 (popup): never closable by oracle or arm, left Verify; platform: reopen when the packaged-app and UI release checklist (docs/live-checks.md) schedules the live run on the lab Mac or Windows PC"
verified: U
evidence: "flutter test test/settings_test.dart test/shell_test.dart test/uiresp7_density_test.dart at nice 19: 36 pass; dart analyze clean"
verify: live
owns:
  - "ui/lib/panels/settings.dart"
  - "ui/test/settings_test.dart"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: no notification switch exists in settings.dart today; players need to turn hero-died, needs-attention and vault-full notifications on or off (defaults on, card notifydefaults). Done when: Settings has one switch per event bound to the notifyapi toggles.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A Settings section shows one switch per notify event (hero-died, needs-attention, vault-full) bound to the notifyapi toggles, default on
- [ ] #2 Widget test and goldens updated; tools/ci/ui-gates.sh passes
<!-- AC:END -->
