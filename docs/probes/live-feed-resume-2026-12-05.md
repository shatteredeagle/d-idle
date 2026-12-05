# Live video resume after a page switch (2026-12-05)

Owner report: moving Live -> Vault -> Live, the video feed resumes late.

## Cause (read from the code, V; no live timing, U)
- Every dashboard page is its own page load (the Vault is a separate page), so leaving Live runs `pagehide`, which closes the stream
  (`web/panels/video/panel.js`, on purpose: no stale connection). Coming back mounts the panel from nothing: an empty box
  ("Waiting for the game picture...") until the stream's first part arrives.
- The first part costs: the capability probe of the lossless feed (a `/api/glance` round trip plus the `palfeed.js` import, up to
  6 s before it falls back) and then the HTTP connect plus the host's first encoded frame. None of that can be skipped safely (one
  transport at a time, `docs/video-feed.md`), so it is hidden instead.
- The reconnect backoff, the hidden-tab pause and the per-host connection limit are not involved on a plain page switch (checked in
  `web/mjpeg.js`: a fresh mount starts with `tries = 0`, no delay).

## Fix
`web/panels/video/poster.js`: the panel keeps its newest picture in `sessionStorage` when the page is left (`pagehide`, tab hidden:
the last JPEG part, or `canvas.toDataURL` for the lossless feed) and paints it at mount, dimmed (`data-stale`), until the first live
picture replaces it. A poster is never counted as a live picture (state, fps) and is dropped after 5 minutes, if it is not an
image data URL, or on any storage error. The stream request itself was already made synchronously at mount (no backoff, no delay)
when no lossless feed is offered; with it, it follows the capability probe as before.

## Numbers
- Time from mount to a picture on screen: before = the cold start of the stream (not measured live; probe of 1 round trip plus the
  first frame), after = the mount itself (poster painted in the same task; `testdata/video_poster.js` asserts it before any
  request is answered).
- NOT measured on a lab bundle with a browser: no game bundle was started for this change (U). To check by hand: open Live, go to
  the Vault and back; the last picture shows at once, dimmed, and turns bright at the first live frame.

Test: `node internal/watch/testdata/video_poster.js internal/watch/web/panels/video/panel.js` (fails on the old panel at "the last
picture is kept"); Go wrapper `TestVideoPanelKeepsLastPicture`.
