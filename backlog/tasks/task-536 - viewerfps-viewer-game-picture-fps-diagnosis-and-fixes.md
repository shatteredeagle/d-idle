---
id: TASK-536
title: 'viewerfps: viewer game picture fps diagnosis and fixes'
status: Verify
assignee:
  - credit-runner
created_date: '2026-11-16T03:31:00Z'
updated_date: '2026-11-27T02:02:00Z'
labels:
  - watch
  - feature
  - lane-api
milestone: m-19
dependencies: []
priority: medium
ordinal: 284000
card: "viewerfps"
owns:
  - "internal/watch/video.go"
  - "internal/watch/videofps_test.go"
  - "internal/watch/web/mjpeg.js"
  - "internal/watch/web/panels/video"
  - "docs/probes/viewer-fps-2026-11-15.md"
  - "internal/watch/glance.go"
  - "internal/watch/videoresume_test.go"
  - "internal/watch/testdata/video_panel.js"
  - "docs/knobs.md"
exclusive: []
contracts: []
result: "Friend (Waterfox, fast PC) reports bad game-view fps. Server was already latest-wins and shares one encode; added /stream?fps=N, duplicate skip, glance stream stats, page low-rate mode + hint + fps line, copy-free parser. Browser fps NOT measured (builder saturated); not verified live. closecards3 Remaining (live): #3 need the live game, a browser or a worker-host run; not verified here. Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: Browser measurement (not done builder saturated). Backlog cleanup 2026-12-20 (bclean-verify1): stays Verify, the only open item is the live check named in live_check."
lane: "later"
live_check: "headless browser against the fixture server with /stream?fps=N for N in 5, 15, 30: success = measured frame rate within 10 percent of N and the glance stream stats line shows it; ADR 0043 allows only CPU fixes of the video view, no new video work"
evidence: "2026-12-24 verifybatch1, tip 8c98abb7e5: go test -p 1 -run 'TestVideoFPSCapAndDuplicateSkip|TestVideoSlowViewer' ./internal/watch PASS (the worker host via labrun, nice 19); the live_check asks for a headless-browser fps measure at 5, 15 and 30 within 10 percent, which was not made; stays Verify"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: friend reports bad fps in the game view. Done when: diagnosis doc, additive fixes, tests green.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Server stats, fps cap, duplicate skip, tests
- [x] #2 Page low-rate mode, hint, stats
- [ ] #3 Browser measurement (not done: builder saturated)
<!-- AC:END -->

Verify batch 2026-12-24 (verifybatch1, tip 8c98abb7e5): go test -p 1 -run 'TestVideoFPSCapAndDuplicateSkip|TestVideoSlowViewer' ./internal/watch PASS (the worker host via labrun, nice 19); the live_check asks for a headless-browser fps measure at 5, 15 and 30 within 10 percent, which was not made; stays Verify
