# Windows bundle smoke and soak (card winsmoke)

> status: current. Smoke ran live 2026-12-10 (G4 MET, docs/probes/windows-smoke-0.1.6-2026-12-10.md); the 8 h soak mode is available but not a release gate (owner 2026-12-10). One command from the head box runs a release's Windows zip on the owner's Windows PC. Tags: V = seen, S = from code, U = not run live. Before the 2026-12-10 run: the script was U live, the PC did not answer ssh (see the probe).

## Command

```
tools/winsoak.sh smoke                       # 30 samples, one a minute
tools/winsoak.sh soak --hours 8              # one sample every 10 minutes
tools/winsoak.sh --dry-run smoke             # print the plan, touch nothing
tools/winsoak.sh smoke --zip F.zip --sums SHA256SUMS   # a local zip instead of the download
```

Config comes from the environment (or `LABWIN_SSH` in `~/.config/d2lab/labwin.env`): `WINSOAK_SSH` (ssh alias of the PC), `WINSOAK_ROOT` (default `C:/d2lab`), `WINSOAK_GAME` (the game files already on the PC, default `C:/d2lab/game`, S the ops docs, game files section), `WINSOAK_WOL_MAC` and `WINSOAK_WOL_BCAST` (both, or no wake attempt). Do not start a long soak without the coordinator.

## What it does

1. `gh release download` of `didle-X.Y.Z-windows-x86_64.zip` and `SHA256SUMS` into a new empty temp dir; sha256 compared (exit 4 on a mismatch). The zip is treated as data: nothing runs on the head box from it.
2. Reaches the PC (exit 3 when it cannot; nothing is started). Copies the zip, hashes it again on the PC, `Expand-Archive` into `<root>/wsSTAMP/x`.
3. Copies only the six game files the validator needs (`d2data.mpq d2exp.mpq d2char.mpq Patch_D2.mpq d2sfx.mpq D2.LNG`, 840 MB; never `default.key`, never a download), runs `didle --version` and `--check`.
4. Registers a scheduled task of the owner (hidden `conhost --headless`; an ssh session's children die with the session, as the 0.1.4 soak found) that runs `tools/winsoak-win.ps1`: `didle.exe --background --name Winsoak --class Sorceress` with NO plan chosen (the app default), one sample per interval, then `didle.exe stop`, a wait, and a check that no process of the folder is left.
5. The sampler writes the same `samples.log` lines as `tools/macsoak.sh` (progress, plan, d2d pids, disk, trip inputs). The head box fetches it every 5 minutes and runs `tools/macsoak.sh --verdict-only DIR`; a `8-tripwires=FAIL` writes `stop.now` and the soak ends early (exit 1). So the TRIP_* knobs of macsoak apply unchanged.
6. At the end: logs and `verdict.txt` land in `~/winsoak-STAMP` (mode 0700), leftover processes are killed, the task is unregistered, the drill folder is deleted.

Smoke adds checks on the log: launched in the background, `status --json` answers, a hero progress line exists, d2d alive in a sample, clvl above 1, kills above 0, `stop exit 0` and no process left. The Setup wizard state is only seen as the first `status` level (the hero is created by `--name/--class`, no browser opens, U for the wizard page itself). Caps: the bundle does not log the engine caps (S), the head box prints its own `effcfg --app` hash as context.

## Test and limits

`tools/winsoak_test.sh` runs the whole script against a fake gh, ssh and scp (hash mismatch, unreachable PC, happy path, dry run). `winsoak-win.ps1` was written without a Windows shell and has never run (U): the first live run is its test. Expected first-run risks: the scheduled task needs the owner logged on (interactive), a very long bundle path (keep path plus 23 under 260), SmartScreen or antivirus prompts on `didle.exe` from a downloaded zip, a firewall prompt for the loopback listener.
