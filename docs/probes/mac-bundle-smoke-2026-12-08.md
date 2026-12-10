# Packaged Mac bundle smoke: save-folder fix (2026-12-08)

Question: does the packaged app list a hero from the owner's layout (`<App Support>/d.idle/bundle/data/save/`) now that savedirs (#2442) is in? The owner's first test of the 0.1.5 draft showed "No saves yet".

## Setup (V, done live)
- Build: workflow `didle-mac-bundle.yml` dispatched on main (version `0.1.5-smoke`, unsigned, run 48009971269, success in 1m41s); bot commit `6c25da7b9` (origin/main at that time), arm64 tarball unpacked on the M4 (the M4 Mac mini).
- Data folder mimicking the owner's layout: `~/macsmoke/Library/Application Support/d.idle/bundle/data/` with `save/` holding one existing lab hero (paladin `Doofer`, clvl 20, from the lab corpus, copied as is; not an owner save). Game folder: a folder of symlinks to the lab's read-only MPQs.
- Start: `didle --background --data <that data folder> --game <game folder> --name Doofer --class Paladin`. The launcher set `D2D_USER_DIR=DIDLE_DATA=<data folder>`. Ports 52228..52237, the soak's untouched.
- Auth: the data folder's token file as a Bearer header (token never logged).

## Results
| Check | Result |
|---|---|
| `didle status --json` | running, dashboard on 127.0.0.1, version 0.1.5-smoke, game ok |
| GET /api/characters | 200, one hero listed: Doofer, Paladin, level 20, active, expansion; no `no_save_dir` (PASS) |
| GET /api/setup/gamecheck | 200, `ready:true`, verdict ok, 1.14d (PASS) |
| GET /watch | 200 (via redirect from /), contains `<header class="top d-band-status">` (PASS) |
| Without token | 401 |
| Setup page does not auto-open | NOT observed (no browser on the M4); inferred only from gamecheck ready |

The "new header" was matched by the status band header only; no newer marker was known.

## Cleanup
`didle stop` ended the launcher ("the bot saves first"), `didle status` then said not running, `~/macsmoke` and the downloaded tarball were deleted. The soak (macsoak, `~/macsoak-bundle`, `~/maclab/data`) was not touched and its d2d was still running afterwards.
