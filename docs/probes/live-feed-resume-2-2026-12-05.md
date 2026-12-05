# Live video resume, second look (2026-12-05)

Owner (build 3): Vault -> Live still shows the empty "Waiting for the game picture..." box. First fix: docs/probes/live-feed-resume-2026-12-05.md.

## Method (V, headless Chrome, own tab)
A throwaway harness served the real watch pages with a synthetic game picture (MJPEG 1354x870 at 12 fps, and the real lossless feed hub at
800x600). A tiny script injected into the page head polled the DOM every 10 ms (placeholder, picture, stale flag, canvas) and logged to
sessionStorage. Pages: Live, characters (stands in for the Vault: another full page load; the Vault route needs the whole bot), Live.
Not measured: Waterfox, the real game, the Mac build (U).

## Findings
- The poster itself works in Chrome when it exists: painted 187 to 234 ms after navigation (panel mounted at 140 to 180 ms), placeholder
  hidden, 980x699 px, opacity 0.55, live picture 10 to 60 ms later (loopback). So the first fix is not broken; its poster is just often absent.
- Cold start without a poster: first picture 759 ms (MJPEG); lossless 1.6 to 2.1 s (stream request at about 400 ms, then main-thread work of
  the page start keeps the first draw back; the player alone draws its first frame 117 ms after start).
- Why the poster is absent in real use (V by code and storage probes):
  1. It lived in sessionStorage: a Live page in a NEW tab or window starts empty (the desktop app and "open in new tab" links do this).
  2. It expired after 5 minutes: a normal stay on the Vault is longer; the box was then empty again.
  3. It was written only at pagehide/hidden: any exit without it (crash, discard, killed tab) left nothing.
- Size is not the cause: the saved JPEG was 13 to 53 KB (data URL), far below the 5 MB quota; the 400000-character cap would drop only
  parts over about 300 KB (raised to 720000, a 512 KiB part).

## Fix (poster.js, panel.js)
posterStore(): writes to localStorage and sessionStorage, reads the newer; max age 12 h (still dimmed); a save every 3 s while live
(never while a poster is still on screen). Test: `node internal/watch/testdata/video_poster.js internal/watch/web/panels/video/panel.js`
(fails first at `posterStore`).

## Before / after (headless Chrome, ms after navigation)
| Case | Before: first thing on screen | After |
|---|---|---|
| Live -> other page -> Live, same tab, under 5 min | poster 187-234 | poster 187-234 |
| same, 1 hour later | empty box until live: 759 (MJPEG), 1560-2130 (lossless) | poster 204 |
| Live opened in a new tab (empty sessionStorage) | empty box, same as above | poster 204 |
| page left without pagehide | empty box | poster (saved at most 3 s earlier) |

## Needs a new build
Yes: web/panels/video/panel.js and poster.js are embedded in the bundle.
