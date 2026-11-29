# Draft (local, NOT posted): "framefeed and cursor verbs: drawn frames for a local viewer" (fork feature F7, offer)

> status: 2026-11-29 (card upstreamindex, TASK-1243). Draft only: an offer, not a request. Nothing pushed or posted. Beyond game.exe (a view tap). Commits on the private remote, branch `didle/integrate-20261129` (tip `1475e4828`). Tags: V, S, U. Index: [../MAINTAINER-INDEX.md](../MAINTAINER-INDEX.md).

PR title (if wanted): `devctl: framefeed writes drawn frames into a two-slot shared file; cursor on|off`

## What it is and why

`framefeed` makes d2d copy every n-th drawn frame into a small shared file with a header, two slots and a sequence number, so a local viewer (a streaming encoder, a web page, a test) reads the latest whole frame without a PNG encode per request and without tearing. The viewer holds a lease: when it stops renewing, the feed stops by itself. It only reads the framebuffer. `cursor off` leaves the pointer sprite (and the held item and identify pointer) out of the drawn frame, for a clean picture; it changes drawing only.

d.idle uses it to show and stream a headless game (no window, no screen capture). Others: anyone running d2d headless who wants to watch it, recording tools, visual regression tests.

## Interface

- Verbs: `framefeed` (path, every n-th frame, lease; renew to keep it; exact argument order in the fork's `docs/control_channel.md`), `cursor on|off`.
- Skips the draw on frames the lockstep clock does not draw (with F1), otherwise independent.

## Tests

`tests/test_framefeed.cpp` (slot protocol), `tests/cursor_verb_d2d.py` (V for `cursor_verb_d2d`: passed on the integration binary; `test_framefeed` S).

## Files touched

`components/screenshot/framefeed.{hpp,cpp}` (new, about 190 lines), `components/screenshot/CMakeLists.txt`, `apps/d2d/session/update.cpp`, `apps/d2d/devctl/verbs.hpp`, tests.

## Commits (pushed)

`22b1d743e`, `2ee12be6d`.

## Risk and maintenance

- Off by default; when on, one memory copy per published frame.
- The file layout (header, two RGBA slots) is a small protocol upstream would own. It maps a file descriptor (V read of the header); whether it builds on Windows was not checked (U).

## Completeness

Built, tested, used by d.idle's viewer on the worker host (S). Windows: not checked (U).

## Offer, not request

Only if a headless view is useful upstream.
