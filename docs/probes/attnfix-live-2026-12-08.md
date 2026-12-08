# attnfix live check on a Linux bundle (2026-12-08)

Live criterion #3 of card attnfix (branch agent/attnfix, commit 6911c90ac). All tags V (run live on the worker host, hidden: no display, `BROWSER=true`, `SDL_VIDEODRIVER=dummy`, loopback only, tray off) unless marked U or S. No token is recorded here.

## Setup
- Bundle folder assembled from the 0.1.0 Linux bundle (engine `d2d/` and its libs unchanged) with `didle`, `bin/d2bot`, `bin/d2dview` rebuilt from attnfix (`go build ./cmd/didlebundle ./cmd/d2bot ./cmd/d2dview`, version string `dev`).
- Private `--data` folder with one cold lab hero (paladin, clvl 20, copied from the lab corpus, no process had it open); game folder of symlinks to the read-only MPQs; started as `didle --console --terminal --data D --game G --name <hero> --class Paladin` under `tools/agentrun.sh` with a TTL. `didle open` was never run. API calls used the data folder's token as a Bearer header.

## Results
| Check | Result |
|---|---|
| Healthy run, `/api/glance` `needs` | one row: `quest:offer:...` sev `info` ("... is ready: Start"); sentence tone ok |
| Healthy run, `didle status --json` | level `running`, `attention` and `attention_items` omitted (0), exit 0 (PASS: an info row no longer raises needs-attention; the pre-fix smoke reported "attention 1" on the same kind of install) |
| Provoke a real warn row | SIGSTOP on this run's own d2d child (found by `DIDLE_DATA` in its environment). After about 100 s, `/api/glance` `needs` had `stuck` sev `warn`, "The bot has not moved for 2 min" (the `resetOfferBeat` row, `cmd/d2bot/glancewire_reset.go`) |
| Status with the warn row | level `needs-attention`, attention 1, `attention_items: [{id: "stuck", text: "The bot has not moved for 2 min", hint: "Reset leaves the game and rejoins; the plan and orders are kept"}]`, summary "running, needs your attention", exit 0 (PASS) |
| Text status | `didle: running, needs your attention (...)` then a `needs you: <text>` line and an indented `hint:` line (PASS) |
| After SIGCONT | within about 40 s level `running`, attention gone (PASS; it cleared on its own, the Reset verb was not used) |
| `didle stop` | "stopping ... the bot saves the hero first", "stopped", exit 0; then `status` "not running" (exit 4); no process of the run left |

Which sources can raise a warn row (S, from code): `stuck` (no loop beat 2 min or no progress 5 min), `journey:blocked`, `vault:keep`, and open `thought:N` questions (`internal/watch/glance_questions.go`). A missing game folder or a stopped engine is not a glance row: the game folder shows in `status` as `game` and as the `game-files` notice.

## Linux smoke open questions, answered from code (S, nothing run)
1. Why `/api/setup` and `/api/setup/state` gave 404: the bundle dashboard mounts only two setup routes, `GET /api/setup/gamecheck` and `GET /api/plans?class=X` (`internal/watch/setupapi.go`, mounted in `internal/watch/funwire.go`). `/api/setup/state` and `/api/setup/start` belong to the container's first-run wizard (`internal/setup`, `internal/server`, `docs/container.md`) and are not part of the bundle. The smoke used the wrong names; its own `/api/setup/gamecheck` check was the right one. V: this run again got 404, 404 and 200 for `/api/setup`, `/api/setup/state`, `/api/setup/gamecheck`.
2. Headless way to print the login link: none supported. `didle open` launches the desktop browser and prints no token (`docs/standalone-bundle.md`, "Background start"); `didle status` never prints it; with the launcher's stdout redirected to a file the link is replaced by "run didle open" (V here: `?t=` appears 0 times in the captured output of a `--terminal` start). Only an interactive terminal start prints it once. Workaround, not a feature: read `<data>/watch.token` (0600) and send it as a Bearer header, or build `http://127.0.0.1:<port>/watch?t=<token>` by hand (port from `didle status --json`). Proposal for a card (not done): a `didle open --print` that prints the link to a terminal only.

## Cleanup
`didle stop` ended the launcher; the throwaway bundle, data, symlinks and run log were deleted. The soak, earned chains, phase2 driver and d2play containers were not touched.
