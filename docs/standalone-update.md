# Updating didle (README block for the portable folder)

> status: current (card upd5-launcher). Design: [design/standalone-selfupdate-2026-12-01.md](design/standalone-selfupdate-2026-12-01.md). Tags: V = tested offline here (httptest and tmp bundles), U = needs the Windows drill (slice 8).

Updates happen only when you ask. didle never downloads or installs anything by itself.

- `didle --update --check` says whether a newer release exists and downloads nothing.
- `didle --update` checks, downloads the archive for this system, verifies the signature, size and hash, unpacks it next to your folder in `.upd/` and asks "Install now? [y/N]". On no, or while another didle runs, it stays staged and is installed the next time you start didle. Your `data/` folder (saves, settings) is never replaced; a copy of the small state is kept in `.upd/data-backup-<version>/`.
- At the next start didle first finishes or undoes any interrupted update, then installs a staged one, tests the new launcher (`--selftest-update`), and starts it. If the test fails, the old version is put back and keeps running.
- `didle --rollback` goes back to the one previous version kept in `.upd/`. `didle --clean-update` deletes `.upd/` (the previous version, backups, a staged update).
- No release key is shipped in a development build: `--update` then says "updates are not enabled in this build".

## Settings (`data/didle.json`)

- `update_check` (default off, absent means off): when `true`, each start sends one request to GitHub's release list (host `api.github.com`; it sends only `User-Agent: didle-updater/<version>`) and prints "Update X is available: run didle --update". It downloads nothing.
- `update_channel`: `rc` shows release candidates (release-candidate manifests are marked `channel: rc`; their versions are plain x.y.z); empty or `stable` hides them.
- Environment `DIDLE_UPDATE=off` disables every outbound update call (for packagers).
- Drill override, DEV ONLY: `DIDLE_UPDATE_BASE=<https URL>` together with `DIDLE_DEV=1` points the release list and asset downloads at a test location (plain http only on a loopback address) so a drill never publishes a visible release. Ignored without `DIDLE_DEV=1`; a bad value is an error, never a fall back to GitHub. It adds no trust: the manifest must still verify against the embedded key, match its tag and pass the floor (tests: `internal/didleupdate/base_override_test.go`, unsigned, wrong-key and tampered manifests refused). Only the override host is reachable while it is set.

## Files

`data/update/state.json` (written by didle, not by the swap code) holds the anti-rollback floor (highest accepted seq and version) and the last applied update; a release below it is refused as a downgrade. `.upd/journal.json` exists only during a swap.

## If a swap is killed

The next start undoes it (V, journal replay is tested at every step in `internal/didleupdate`). On Windows there is a window of microseconds with no `didle.exe`; if the folder ends up without a launcher, copy `.upd/old/didle.exe` back (U, design section 8).

## Windows drill (U)

Whether the running `didle.exe` can be renamed is unproven; until the drill, Windows uses a helper: this launcher copies itself to a temp file, starts it with `--swap-from <folder>` and exits; the helper waits for the data lock, swaps, and prints "start didle again".
