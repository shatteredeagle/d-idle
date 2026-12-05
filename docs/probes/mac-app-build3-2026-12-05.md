# Probe: kit3 for the next notarized d.idle.app (2026-12-05)

> status: current. Card `macbuild3`. Follows [mac-menubar-2026-12-05.md](mac-menubar-2026-12-05.md). The Mac is the M4 mini (macOS 27). Tags V (observed) or U.

Main at `6320221c2` contains appfresh (BUILD stamp, refresh rule, `bundle.prev`), openwait (the page waits for the dashboard), mactray, livefeed and linuxtray. The owner needs one new notarize run. Nothing was notarized here: the notary profile is not readable from agent sessions.

## What is on the Mac

- `~/macapp-work/kit3`: same layout as kit2 (`tools/macapp.sh`, `tools/macsign.sh`, `release/macos`, `assets/branding/final`, `launcher`, `didle`). `didle` is `./cmd/didlebundle` cross built from main for darwin/arm64 the way the release job does (`CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags "-X main.bundleVersion=0.1.4 -X main.botCommit=<main tip> -X main.version=0.1.4"`); the version is 0.1.4 because the base bundle copy is the 0.1.4 one. V: `didle --version` prints `didle 0.1.4 (bot commit 6320221c2...)`. `launcher` is `./cmd/didleapp` (`-trimpath`, no stamp).
- `~/macapp-work/notarize-app3.sh`: kit2's structure (copy `~/sign-work/didle-0.1.4`, swap in kit3's `didle`, `macapp.sh --notarize --dmg`, staple, validate), plus: the profile check prints notarytool's own error text and the hint "if this says the keychain is locked or the profile is missing, run `security unlock-keychain ~/Library/Keychains/login.keychain-db` then rerun"; after the build it fails unless `Contents/Resources/bundle/BUILD` exists and `d.idle-menubar` carries the Developer ID authority. Output: `~/macapp-work/notarized3/` and `~/macapp-work/notarize-result3.txt`. `DRYRUN=1` builds and signs only (no profile check, no notarize, no staple) into `work3dry`/`notarized3dry`.
- V: `bash -n` passes; the dry run in the GUI session (`open -a Terminal x.command`, the keychain is only usable there) ended `DRY RUN OK`, BUILD stamp present, helper signed (hardened runtime, Team ID set), `codesign --verify --deep --strict` valid. The first dry run failed in my own check (`codesign -dv` without `--verbose=2` hides Authority lines); fixed. The dry-run outputs were deleted.

## Local checks of the signed, unnotarized app (ssh session, `DIDLE_APP_SUPPORT` scratch folder, `DIDLE_NO_TRAY=1`, a stub `open` that logs the HTTP code of the page it is given)

| Check | Result |
|---|---|
| First run installs the working copy | V. `bundle/` appeared; `bundle/BUILD` equals the app's stamp. |
| Real d2d in game against the real game folder (read only) | V. Hero `Buildy` (fresh, created by d2d in the scratch folder; no memory writes: writes after start none). After 2 minutes: running, dashboard port up, 19 kill lines in `d2d.log`, tray model `needs-attention` (same as earlier probes; reason not read). |
| `didle tray model --json` from the working copy | V. Schema 1, darwin, state `starting` then `needs-attention`. |
| openwait | V. A no-argument launch (the double-click path, `--background --open`) called `open` 3 s after the start, and the page answered HTTP 200 at that moment. (With `--open` given inside the first args run the child printed the "run didle open" line and did not call `open`; U why, the double-click path is the one that matters.) |
| App with a different BUILD refreshes | V. Message `refreshed the working copy 0.1.4 -> 0.1.4 (data kept; the previous copy is .../bundle.prev)`; `bundle/BUILD` became the new stamp; `bundle/data/marker` kept; a stale file in `bundle/` removed. The second app's BUILD file was edited by hand after signing, so its seal is not valid: only the refresh rule was tested, not signing. |
| Cleanup | V. Scratch folder removed, no process of this card left, `~/didle-0.1.4`, the owner's Application Support and the two bundle soaks untouched. Disk: 14 GB free before and after. |

U: notarization, stapling, Gatekeeper acceptance of the new app (needs the owner's Terminal).

## The one line for the owner

`bash ~/macapp-work/notarize-app3.sh`
