# Packaged Linux bundle smoke (2026-12-08)

Linux twin of `mac-bundle-smoke-2026-12-08.md`. Question: does the packaged 0.1.5 Linux bundle list a hero from a packaged data layout, and do the dashboard basics answer? All tags below are V (done live on the worker host, hidden: `SDL_VIDEODRIVER=dummy`, loopback only).

## Setup
- Asset: `didle-0.1.5-linux-x86_64.tar.gz` (222 MB) from the draft release didle-v0.1.5 of our own repo; `sha256sum -c` against the matching SHA256SUMS line: OK. Unpacked into its own empty dir.
- Data folder (private, `--data`): `save/` with one cold lab hero (paladin, clvl 20) copied from the lab corpus (copy of a stored split, no process had it open; not an owner save). Game folder: symlinks to the lab's read-only MPQs. The bundle has no game data.
- Start: `didle --console --terminal --data <d> --game <g> --name <hero> --class Paladin`, under `tools/agentrun.sh` with a TTL. The launcher picked random free loopback ports and set `XDG_*` under the data folder, so nothing of the real install was used.
- Auth: the data folder's `watch.token` as a Bearer header (never logged). Note: `didle open` is not a way to print the link; it launches the desktop browser (see below).

## Results
| Check | Result |
|---|---|
| `didle status --json` | running, dashboard on 127.0.0.1, version 0.1.5, game ok, level needs-attention (attention 1) |
| GET /api/characters | 200, one hero: Paladin, level 20, active, expansion; no `no_save_dir` (PASS; packaged layout `<data>/save`) |
| GET /api/setup/gamecheck | 200, installed, ready:true, verdict ok, 1.14d (PASS) |
| GET /watch | 200, contains `d-band-status` header (PASS) |
| No token: /api/characters, /watch | 401, 401 (PASS) |
| Setup first run | hero found, game ok: no setup needed. The "attention 1" reason was not identified; /api/setup and /api/setup/state do not exist (404) |
| Engine | d2d ran headless, `alive: 246 frames/5s`, no crash in the first 30 s |

## Findings
- `didle open` on a headless run tried to open the desktop browser ("opened the dashboard in your browser") and left a `didle ... tray run` process behind after `didle stop`. The brief said `didle open` prints the token; it does not (U for other cases). The tray process had to be stopped by pid.
- Packaged default data folder is `<bundle>/data` (from `didle -help`), not `$XDG_DATA_HOME`; this smoke used `--data`, so the default was not exercised.

## Cleanup
`didle stop` ("the bot saves first") then `didle status`: not running. Tray process stopped, throwaway dirs and the download deleted. Soak, earned chains and other agents' processes untouched.
