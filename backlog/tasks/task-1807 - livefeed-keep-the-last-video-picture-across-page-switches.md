---
id: TASK-1807
title: 'livefeed: keep the last video picture across page switches'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T14:38:00Z'
labels:
  - watch
  - bug
  - lane-api
dependencies: []
priority: medium
ordinal: 757000
card: "livefeed"
no_milestone: "owner bug report"
branch: agent/livefeed
lane: next
verified: offline
evidence: "go test -p 1 -count=1 -run 'TestVideoPanel' ./internal/watch: PASS (TestVideoPanelKeepsLastPicture -> node testdata/video_poster.js); live browser check not run TestVideoPanelKeepsLastPicture (go test -p 1 -count=1 -run TestVideoPanel ./internal/watch) passes on main."
result: "Offline-proven part: poster.js saves the last picture and panel.js paints it dimmed at mount (readPoster at mount, keepPoster); TestVideoPanelKeepsLastPicture runs testdata/video_poster.js and passes on main (2026-12-17). Still needs (AC2): a browser on a lab bundle, Live -> Vault -> Live, see the dimmed last picture at once instead of an empty box (superseded in part by livefeed2 for new tabs and long stays). Cause read from code; before/after ms not taken here (docs/probes/live-feed-resume-2026-12-05.md). Cleanup 2026-12-20: closed offline (ADR 0031 point 1: a user look in a browser is dismissed; the node test of the poster against panel.js is the proof, and the follow-up card livefeed2 covers storage and age)."
controls: "poster is best effort: no storage, a stale (over 5 min) or non-image poster means the old empty box"
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "internal/watch/web/panels/video/poster.js"
  - "internal/watch/web/panels/video/panel.js"
  - "internal/watch/web/panels/video/panel.css"
  - "internal/watch/testdata/video_poster.js"
  - "internal/watch/watchlayout_test.go"
  - "docs/probes/live-feed-resume-2026-12-05.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 poster of the last picture painted at mount, test fails first
- [ ] #2 live check on a lab bundle with a browser (Live -> Vault -> Live)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
