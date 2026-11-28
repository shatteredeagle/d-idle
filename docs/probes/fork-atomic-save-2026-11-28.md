# Fork atomic save (A1), cherry-picked onto the lab round, 2026-11-28

> status: current (2026-11-28, request A1 of [fork-requests-2026-11-28.md](../design/fork-requests-2026-11-28.md), owner's go for the cherry-pick onto the round the sandboxes run today). Patch on the private fork, pushed, built, tested headless. NOTHING was switched: the lab binary, the sandbox binaries and the sandbox image are unchanged. Tags: V = verified (how said), S = read in a doc or log, U = unverified.

## Where the patch sits

- Private fork branch `didle/atomic-save-20261128`, commit `69e8e62a7bec1f884e0ffcfa5345740773c33422` (V: `git ls-remote <private remote> refs/heads/didle/atomic-save-20261128` printed it after the push). One commit, no patch text in this repo.
- Base: `didle/directequip-20261125` tip `4c5d1ae03` (V). That branch holds `b057d7dd8`, the commit the running lab binary was built from: `~/d2d-lab/featuresoak/bin/d2d.lab` has the same sha256 (prefix `3a73eca2fd7d2f0a`) as the builder output `d2d.devp29-b057d7dd-linuxbuild` (V: `sha256sum` of both). The three commits after `b057d7dd8` on that branch are tests only (S: subjects). The rebased branch `didle/rebase-20261128` was not touched.
- U: which image the sandbox CONTAINER runs today (`d2dbot:devp27` on 2026-11-25 per [sandbox-devp30.md](../process/sandbox-devp30.md), S). The patch touches only `character_store.hpp` and the `.key` writer, so it should cherry-pick onto that round too; not tried.

## What the save code really did (corrects the request)

The request assumed the `.d2s` was written in place (U there). It was not: `CharacterStore::replace` already wrote `<name>.d2s.tmp` and renamed it. The bug was the error check (V: read in the fork source, and reproduced, below):

- the temp file was written with an `ofstream` and checked BEFORE the stream's close. A save (about 1 to 2 KB) sits in the stream buffer, so the real write happens at the close, its error (ENOSPC) is never seen, and the short or empty temp file is renamed over the live file. On a full disk that is a 0 byte `.d2s`, the incident.
- no `fsync` of the file or the folder.
- `.d2s.bak` was made only once (the first save over a file d2d did not make), which is why the only `.bak` was a level 1 file days old.

## The patch

- New header `components/d2s/save_file.hpp`, `write_file_atomic(file, bytes, keep_bak)`: `open` `<file>.tmp` in the same folder, checked `write` loop (EINTR, short writes), `fsync`, checked `close`, optional `.bak`, `rename`, `fsync` of the folder. Any error: temp file removed, live file untouched, the answer names the file and the errno.
- `CharacterStore::replace` uses it. The replaced `.d2s` becomes `.d2s.bak` (a hard link, so it needs no free space; a copy where links fail) when it is a whole save: magic, size field equal to the length, checksum. A file that is not whole becomes `.bak` only when there is no `.bak` yet (keeps the old first-save behaviour the smoke test asserts); it never replaces an existing `.bak`. A failure logs one ERROR line `SAVE FAILED, kept the previous <file>: <reason> (errno N)` and the `save` verb answers `err couldn't save ...`; the game keeps running.
- `<name>.key` and `default.key` are written the same way (no `.bak`).
- Fault injection for drills, default off: env `D2D_SAVE_FAIL_AFTER=<n>` makes every save-file write fail with ENOSPC after `n` bytes of that file. Unset or not a number: no effect.
- Not done (U, left for A2/A3): the automap files `.map` / `.ma0`.. are updated in place record by record (game.exe's own scheme) and were not changed; no shared stash file exists in this round (S: no writer found by grep); the load-time refusal of a 0 byte or bad `.d2s` (request 6) and request 7 are not in this patch.

## Verified

| What | How | Result |
|---|---|---|
| Root cause | `tools/didle/save_drill.cpp` in the fork (g++, no root): RLIMIT_FSIZE 512 bytes, SIGXFSZ ignored, a 1500 byte save over a 1400 byte one on a real filesystem | V: the pre-patch pattern answers success and leaves the live file at 512 of 1400 bytes (LOST); the patched writer answers `File too large (errno 27)`, live file and `.bak` byte-identical, no `.tmp` |
| Writer unit test | `tests/test_save_file.cpp` (registered by the tests glob), compiled with g++ 16 on the worker host and run | V: pass. Covers new file, `.bak` rotation, `keep_bak` off, the hook at 100 bytes and at 0, a non-number hook value, and a real EFBIG |
| Build | `FORK_DEVP=9029 JOBS=3 fork-rebase-builder.sh build didle/atomic-save-20261128` (the builder, d2d only, slash-free ref `devp9029`; 9029 is a lab-only number, no image) | V: rc 0 in 394 s |
| Headless d2d drill | `tests/save_atomic_d2d.py` on the builder (`FORK_TESTS=save_atomic_d2d ... test`): hero made and saved three times; second start with `D2D_SAVE_FAIL_AFTER=100`, gold changed, `save` | V: rc 0. The verb answered `err couldn't save ...Atomy.d2s: write ...Atomy.d2s.tmp: No space left on device (errno 28)`; `.d2s` (962 bytes, whole) and `.bak` byte-identical after the save and after quit; no `.tmp`; the `SAVE FAILED` line in the log; third start loads the hero with the old gold |
| Regression | same runner: `smoke_d2d` (asserts the `.d2s.bak` of a synthetic save), `lab_verbs_d2d`, `item_verbs_d2d`, `vault_verbs_d2d`, `devp29_d2d`, `merc_verbs_d2d` | V: all rc 0. `quests_d2d` skipped itself (rc 77, U). Not run: upstream ctest, the rest of the verb tests, Proving Ground, bot-side real-d2d tests |

Not verified (U): a real full tmpfs (needs root to mount; RLIMIT_FSIZE gives the same failed `write(2)` path, ENOSPC through the hook); a kill between write and rename (by construction the live file is either the old or the new one, both whole; no test); Wine or container volume semantics of the folder `fsync`; the sandbox container image; any live game.

## Binary

- `~/d2d-lab/fork/bin/d2d.devp9029-69e8e62a-linuxbuild`, 18442136 bytes, sha256 prefix `ab9343bf86e43e4e` (V: builder output line).
- The same file copied as `~/d2d-lab/featuresoak/bin/d2d.lab-atomicsave` beside the lab binary (V: sha256). `d2d.lab` itself is unchanged (sha256 prefix `3a73eca2fd7d2f0a`, V).

## How to switch (steps only, owner's go each; not done)

Lab slots (Proving Ground, feature soak):
1. Copy every hero file of the slot's save folder aside first.
2. The binary is already beside the old one (see Binary). Point the slot at it: run the wave with `d2d.lab-atomicsave` in place of `d2d.lab`, or rename `d2d.lab` to `d2d.lab-devp29` and `d2d.lab-atomicsave` to `d2d.lab`. Rollback: the old file, unchanged.
3. Check: one save verb answers `ok`, the `.d2s` is whole (`d2bot ops save check`), a second save leaves a whole `.d2s.bak`.

Sandbox container:
1. Find the image it runs (`docker inspect` on the sandbox host). If it is not the devp29 round, cherry-pick `69e8e62a7` onto that round's branch first (a new branch, pushed the same day), and build that.
2. `FORK_DEVP=<new number> fork-rebase-builder.sh image <branch>` (load only), then the backup and `recreate-current.sh d2dbot:<tag>` of [sandbox-devp30.md](../process/sandbox-devp30.md); rollback: recreate with the old tag.
3. Watch 60 minutes as for devp27; in the log no `SAVE FAILED` line; `d2bot ops save check` valid.

Later: the rebase branch (`didle/rebase-20261128`) needs the same commit before its own switch (request B0); `character_store.hpp` there was not compared (U).
