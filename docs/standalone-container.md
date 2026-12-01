# Standalone app: the container as a second packaging of the same launcher

> status: design note (card ctrlauncher). Nothing here changes the deployed container; the entrypoint is untouched. Companion of [standalone-bundle.md](standalone-bundle.md) and [standalone-bundle2.md](standalone-bundle2.md). Decision: the container stays, as a second packaging of the SAME launcher (research recommendation, user decision D1).

## Today: two descriptions of one process plan

- Desktop: `cmd/didlebundle` (the `didle` launcher) builds the plan in `BuildPlan` (plan.go): the tap (`d2dview`) and `d2bot --backend d2d --managed`, their env and the sockets.
- Container: `deploy/d2d-container/entrypoint.sh` builds the same two commands in shell (tester profile = bot mode plus ladder, watch screen, tap video). plan.go says it "mirrors the bot mode of entrypoint.sh".
- Nothing ties them together, so a flag added to one is silently missing from the other. This card adds the missing tie, offline and with no behaviour change (V: `go test ./cmd/didlebundle`, below).

## What ships in this card

1. `didle --dry-run --json`: the resolved plan as JSON on stdout (tap and bot command, the environment the launcher adds, sockets, dashboard, token file). Tokens are masked, inherited variables are left out, the "game folder" line goes to stderr. One flag, no new mode: `--json` only qualifies `--dry-run` and is refused alone (the plain-text form stays the default).
2. `cmd/didlebundle/drift_test.go`: parses `entrypoint.sh` as text (no shell, no Docker) and compares, for the tester profile, the exported variables (with literal values and `${X:-default}` defaults), the d2bot flags (with literal values) and the d2dview flags with `BuildPlan`. A difference fails the test unless it is in a short allowlist with a reason. A stale allowlist entry fails too. Mutation check (V, run by hand): changing `--d2d-nice 0` or the `D2BOT_LADDER_STORE` default in the script makes the test fail.

## Target: the container calls `didle`

The container would run `didle` (a linux build, shipped next to `d2bot`, `d2dview`, `d2d` in `/opt/...`) as its launcher instead of starting the two processes itself. `didleboot` (the boot shim, ENTRYPOINT `tini -- boot --launcher /opt/d2lod/entrypoint.sh`) keeps selecting the release; only the file it hands over to changes from a shell script to `didle`.

What the container must still do itself (the launcher does not and should not):

| Concern | Where it stays |
|---|---|
| Display | none needed: d2d is headless with `SDL_VIDEODRIVER=dummy` (image ENV); there is no Xvfb in `Dockerfile.d2d` (V: grep of the Dockerfile). Nothing to move. |
| Mounts and paths | `/game` read-only, `/data` volume, `/run/d2d` socket dir: image ENV `D2D_*`, `D2BOT_DATA`, `XDG_*`, `HOME` and compose; the launcher takes them as `--game`, `--data`, `DIDLE_DATA`. |
| User | `USER d2` in the Dockerfile; tini as PID 1 (zombie reaping, signals). |
| Ports | publishing 8891/8892 is compose; see "Gaps" for the fixed bind. |
| First run | `d2dsetup` wizard (web, token URL) versus the launcher's terminal wizard: kept container-side until the two are unified. |
| Self-update | `didleboot` and the release layout, unchanged. |

## Entrypoint lines a switch would replace (entrypoint.sh, current text)

Replaced by one `exec didle --game "$D2D_DATA" --data /data --name "$name" --goals "$D2BOT_GOALS" ...` (tester only; bot and d2d modes keep the script until the tester profile is proven):

- The tester block: the `export D2BOT_LADDER=1 ... D2BOT_WATCH_TAP_URL=...` lines, the token generation (`D2DVIEW_TOKEN=$(head -c 24 /dev/urandom ...)`) and `tapjpeg="-jpeg ..."`.
- The command construction: `args="--backend d2d --managed ..."` and its five `[ ... ] || args="$args ..."` lines, the `d2dview -addr ...` launch line and the `eval exec d2bot ...` line.
- `case ${D2D_MODE:-lockstep}` (the launcher is realtime; the lab modes stay on the script).
- The `stop()` trap and the `wait` tail (the launcher supervises and stops its children, saving first).

Stay in the script: the mode switch and `exec "$@"`, the `/game` MPQ check, `d2dsetup` and `wizard.env`, the `active-char` Character Select override, the `saved=` probe if `didle` keeps the container path layout (V: `HasSave` looks at the data root, the script also looks at `$XDG_CONFIG_HOME`; U whether they agree on a real volume).

## Drift found today (V: the test, with these entries in its allowlist)

- Only in the entrypoint: `D2BOT_WATCH_ACCESS_FILE` (wizard access file; the launcher keeps access in `didle.json`) and `D2BOT_GOALS` (the plan passes `--goals` instead; equivalent).
- Only in the plan: `D2BOT_DATA`, `XDG_*`, `SDL_VIDEODRIVER` (image ENV in the container, so equal there; the entrypoint only assigns `XDG_*`, never exports them) and `SDL_AUDIODRIVER` (the image sets `ALSOFT_DRIVERS=null` instead: U whether the engine needs it).
- Different by design: watch/answer/tap addresses and origins (fixed 8891/8892/8893 versus free loopback ports).
- d2bot flags only in the entrypoint: `--seed`, `--no-save`, `--run-for` (lab env, no launcher setting).
- No value drift on the shared flags and variables (`--d2d-nice 0`, `--toggle autoloot=off,autoparty=off`, `D2BOT_LADDER_STORE=shared`, `D2BOT_SUPERVISE=1`, the video variables, the `d2dview` flag set including `-jpeg`).

## Gaps before the switch (not done here)

- Fixed ports and bind: the container publishes 8891/8892 on `0.0.0.0` inside the container; the launcher only picks free loopback ports and allows a non-loopback bind only for a private or Tailscale address with a token. Needs an explicit `--ports` / container bind decision.
- Lab modes (`lockstep`, `timescale`, `--seed`, `--no-save`, `--run-for`) stay in the script.
- Any switch needs a live container run (`tools/d2d-container` smoke) that this card did not do (no Docker).
