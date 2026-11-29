# Draft (local, NOT posted): "Write the character file atomically and keep the last whole save" (fork feature F14, offer)

> status: 2026-11-29 (card upstreamindex, TASK-1243). Draft only: an offer, not a request. Nothing pushed or posted. Beyond game.exe in mechanism (game.exe's own save write is not modelled), but it fixes a data-loss bug every d2d player can hit. Commits on the private remote, branch `didle/integrate-20261129` (tip `1475e4828`). Tags: V, S, U. Index: [../MAINTAINER-INDEX.md](../MAINTAINER-INDEX.md). Background: [../../design/fork-save-atomic.md](../../design/fork-save-atomic.md).

PR title (if wanted): `d2s: save files are written to a temp file, checked, fsynced and renamed; a failed save keeps the old file`

## What it is and why

On 2026-11-28 a disk filled while d2d saved, and the hero's `.d2s` was left at 0 bytes; the only `.bak` was days old. The cause (V, the fork commit's own analysis): the character store checked its stream before closing it, so a save that fit in the stream buffer was flushed only at the close, the disk-full error there went unseen and the short temp file was renamed over the live file.

The change: one helper writes a save with checked writes, `fsync`, close, rename and an `fsync` of the folder; any error removes the temp file, leaves the live file as it was and logs one error line ("SAVE FAILED, kept the previous ..."). The replaced `.d2s` becomes `.d2s.bak` (a hard link) only when it is a whole save (signature, size field, checksum), so a bad file never replaces a good backup. The `.key` file goes the same way. A test hook (`D2D_SAVE_FAIL_AFTER=<n>`, default off) injects ENOSPC after n bytes.

Who needs it: every d2d player (a full disk, a crash or a power cut during a save). d.idle needed it after losing a hero.

## Interface

No flag; the save path changes for everyone. Env `D2D_SAVE_FAIL_AFTER` for tests only. The `save` verb answers `err` with the errno when the write fails.

## Tests

`tests/test_save_file.cpp` (the hook and a real EFBIG through RLIMIT_FSIZE), `tests/save_atomic_d2d.py` (headless: a failed save leaves `.d2s` and `.bak` byte-identical, no `.tmp` left, the hero loads with the old gold), `tools/didle/save_drill.cpp` (the old pattern loses the file, the new one does not) (V: `test_save_file` and `save_atomic_d2d` passed on the integration binary, docs/probes/fork-integration-2026-11-29.md).

## Files touched

`components/d2s/save_file.hpp` (new, about 150 lines), `components/game/character/character_store.hpp`, `apps/d2d/session/controls.cpp`, tests, `tools/didle/save_drill.cpp` (would stay in the fork). About 490 lines with tests.

## Commits (pushed)

`f93afaed4` (cherry-pick of the devp30 line's `69e8e62a7`).

## Risk and maintenance

- Touches the save path of every hero. Rename across folders is avoided (temp file in the same folder). Windows: `rename` over an existing file and folder `fsync` differ there (U: not built or run on Windows).
- The side files (`.map`, `.ma0`.., a shared stash) are not covered yet (S: fork-requests A3, open).

## Completeness

Built, unit- and headless-tested, running on the d.idle sandboxes since 2026-11-28 (S: the devp30 atomic-save build). Not tested on Windows (U).

## Offer, not request

Of the fork-only features this is the one most likely useful to all players; offered as a plain bug fix if the maintainer wants it, with no d.idle specifics.
