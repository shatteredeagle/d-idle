---
id: TASK-2330
title: 'viewerfps2mac: Mac app video at the viewerfps1 rate (framefeed ring, -fps 25)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T22:37:00Z'
updated_date: '2026-12-07T21:46:00Z'
labels:
  - watch
  - bug
milestone: m-19
dependencies: []
priority: medium
ordinal: 2272000
card: "viewerfps2mac"
branch: agent/viewerfps2
lane: next
verified: live
owns:
  - "cmd/didlebundle"
  - "cmd/d2dview"
  - "docs/viewer-fps.md"
evidence: "go test -p 1 ./cmd/d2dview ./cmd/didlebundle ok (TestTapAsksForVideoRateAndRing); M4 run of the app bundle before and after: docs/viewer-fps.md section 9"
result: "didle now passes -fps 25 -feed auto to d2dview. M4, same bundle, fresh Paladin, one stream client: screenshot source 5.2-5.6 fps (grab 38-45 ms on d2d's game thread) -> framefeed 17.1 fps (grab 0.4 ms, encode 13 ms, d2dview CPU 24 percent, d2d CPU 47 -> 34 percent); kills about 21 per minute both ways. NOT measured on the Neo (A18) or the page on a browser; Low rate toggle untouched."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the app (Mac, 2026-12-05 owner report: 6 fps) started d2dview with no -fps and no -feed, so it sampled 6 fps through the screenshot verb. Done when: the launcher asks for -fps 25 -feed auto and the M4 shows the framefeed source.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The app's d2dview launches with -fps 25 -feed auto (launcher test)
- [x] #2 Measured on the M4: source framefeed, fps before and after, bot pace unchanged
<!-- AC:END -->
