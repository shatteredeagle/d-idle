---
id: TASK-74428
title: >-
  h264prod-go: H.264 live video server side (contract 1.7, relay wired, ffmpeg
  packaging hook)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-14T01:17:00Z'
updated_date: '2026-12-15T22:31:00Z'
labels:
  - watch
  - feature
  - lane-api
dependencies: []
priority: medium
ordinal: 68753000
card: "h264prod-go"
no_milestone: "owner decision 2026-12-13, pre-RC"
branch: agent/h264prod-go
lane: parked
verified: offline
evidence: "merged via queue #3235 (commit cea3c6e, 2026-12-14); not verified live"
result: "Contract 1.7 (GET /stream.h264 fMP4, video block in /api/config), relay wired into watch.Serve and d2bot --watch-video-codec mjpeg|h264|auto, ffmpeg/encoder discovery, didlepack --ffmpeg hook, docs/ffmpeg-packaging.md. Tested with a fake ffmpeg; NOT verified live (tap to ffmpeg to mpv, VAAPI, VideoToolbox). | Cleanup 2026-12-20 (bclean-verify7): kept in Verify, live check still wanted: tested with a fake ffmpeg only; the release notes list H.264 playback as NOT VERIFIED; no new video work (Freeze) | Cleanup 2026-12-20 (bclean-verify7): kept in Verify, live check still wanted: tested with a fake ffmpeg only; the release notes list H.264 playback as NOT VERIFIED; no new video work (Freeze)"
live_check: "d2bot --watch-video-codec h264 with the real ffmpeg on the worker host, open GET /stream.h264 in mpv for 60 s; success: fMP4 plays, /api/config has the video block (docs/ffmpeg-packaging.md)"
lane_note: "owner 2026-12-26 (popup): never closable by oracle or arm, left Verify; platform: reopen when the packaged-app and UI release checklist (docs/live-checks.md) schedules the live run on the lab Mac or Windows PC"
owns:
  - "experiments/h264proto"
  - "backlog/tasks/task-74424 - h264proto-H.264-live-video-prototype.md"
  - "internal/watch/h264"
  - "cmd/h264serve"
  - "internal/watch/h264wire.go"
  - "internal/watch/h264wire_test.go"
  - "internal/watch/views.go"
  - "internal/watch/serve.go"
  - "internal/watch/testdata/contract"
  - "cmd/d2bot/ladder.go"
  - "cmd/d2bot/ladder_h264_test.go"
  - "cmd/d2bot/ladder_test.go"
  - "cmd/didlepack"
  - "docs/contracts/watch-api/vq.md"
  - "docs/ffmpeg-packaging.md"
  - "internal/watch/hub.go"
  - "internal/watch/apiadd_test.go"
  - "internal/watch/events_resume_test.go"
  - "internal/watch/testdata/config.json"
  - "data/ffmpeg"
  - "docs/research/h264-prototype-2026-12-13.md"
exclusive: []
contracts: []
board_note: "agent/h264prod-go card merged to origin/main (cea3c6eac9, files in owns changed) despite status Deferred; closed by board-drift 2026-12-29 from git, not a live check"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 contract 1.7 doc committed
- [x] #2 relay wired into watch.Serve and d2bot --watch-video-codec
- [x] #3 ffmpeg discovery and encoder choice with fallback to MJPEG
- [x] #4 didlepack carries an ffmpeg binary, licence and release step documented
- [x] #5 tests with a fake ffmpeg pass, GOOS=windows vet clean
<!-- AC:END -->
