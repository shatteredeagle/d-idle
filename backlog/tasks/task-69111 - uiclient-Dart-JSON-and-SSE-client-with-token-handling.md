---
id: TASK-69111
title: 'uiclient: Dart JSON and SSE client with token handling'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-12T00:20:00Z'
labels:
  - watch
  - feature
dependencies:
  - TASK-69108
priority: medium
ordinal: 68706000
card: "uiclient"
no_milestone: "owner decided Flutter 2026-12-10; native app UI week one, parallel to release work"
branch: agent/uiclient
lane: next
verified: U
owns:
  - "ui/lib/data/"
  - "ui/test/fixtures/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Week-one card 4 of 10. Dart tests run on the lab Mac (not the worker host, not the small box: 4 GB). Fixtures from the real handlers; the real viewer port is optional. Mac work only through tools/labmac.sh on the lab Mac mini (load about 1.0 on 2026-12-11); GUI isolation: never on the owner's desktop, the worker host or the owner's Neo; capture only your own window. Plan: docs/research/flutter-app-week-one-plan-2026-12-11.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 reads hero, vault and quests from the fake uishots server and renders models; unknown fields ignored (test); schema higher than known renders an update-the-app state (test)
- [ ] #2 SSE: re-fetch on change, reconnect after a server restart within a test, a hero switch gap treated as expected for a bounded time
- [ ] #3 token from the environment (DIDLE_UI_TOKEN, DIDLE_UI_ADDR proposed names), never argv, never written to disk; a 401 re-reads the token once then shows not-connected (test)
- [ ] #4 flutter analyze, dart format --set-exit-if-changed and flutter test exit 0 on the lab Mac
<!-- AC:END -->
