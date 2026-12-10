# Windows smoke of the 0.1.6 bundle, 2026-12-10 (cards winpsfix, winsoft follow-up)

> status: current. Tags: V seen in this run, S from code, U not checked.

GATE G4: MET (30 of 30 samples, 0 deaths, every smoke check passes once the by-design tray helper is excluded from the clean-stop check; see Follow-up probe)

## Binding
- Bundle: `didle-0.1.6-windows-x86_64.zip` of the draft release `didle-v0.1.6`, sha256 `c208b81f156563ef645c0cad16ef4a004a53ab39b09cb122b24d28cd49c41411`, equal to the `SHA256SUMS` line and equal again on the PC after the copy (V, winsoak.log).
- Bot commit inside the bundle: `1767faa24f671d28bb8d724fca3ad3db8e7fd1b8` (V, `didle --version` on the PC).
- Config hash: `effcfg --app` printed `bfaf8094fdc6` for the head box checkout (context only, the PC run uses the bundle's own preset; the verdict line `9-config` stays UNKNOWN on Windows, U).
- Host: the owner's Windows PC over ssh, a scheduled task of the owner (S4U logon, no desktop session), game files copied from the PC's existing 1.14d folder (six files, no key file, V `didle --check`: all required files present).

## Result (V, `tools/winsoak.sh smoke`, run `ws20261210-1110`)
- 30 of 30 samples, one a minute. Verdict: 1-no-crash PASS, 2-no-stall PASS, 3-memory PASS (d2d max rss 592456 kB), 4-deaths PASS (0), 6-disk PASS, 7-points-spent PASS, 8-tripwires PASS (m10 checkpoint, engine flags present), 5-clean-stop FAIL, 9-config UNKNOWN.
- Smoke checks: launched in the background PASS, `status --json` answers PASS, hero created and played PASS, d2d alive PASS, clvl 4 > 1 PASS, kills 251 > 0 PASS, clean stop FAIL.
- Bot log: 256 kills, 0 deaths, 0 errors, 1804 active seconds, hero saved on stop (V d2bot.log `summary`, `stopping d2d (save and quit)`, `supervise: child ended, not restarting`).
- Clean stop FAIL as first run, re-judged PASS (see Follow-up probe): one `didle.exe` of the drill folder was still running at the sampler's check 45 s after the stop returned (`stop exit 0`); a later look at the PC showed no didle, d2d or d2bot process. So it exits late, not never (V); whether it is the bundle's launcher lingering or a sampler artifact was not investigated (U). Next step: poll the process list every 5 s after a `didle.exe stop` on the PC.

## Earlier attempts the same day (script bugs found and fixed, branch agent/winfix, task winpsfix)
1. PowerShell replies carried CR and CLIXML progress, so the drill-folder step failed: replies are now stripped.
2. The scheduled task used an interactive logon and never started because nobody was logged on: now S4U.
3. The first fetch (30 s in) judged "no sample" as a tripwire FAIL and stopped the run: tripwires are judged from 3 samples on.
4. Fetched `samples.log` had CRLF and `didle stop` output in UTF-16, so the flag check (`--item-verbs\r`) failed: CR and NUL are stripped, stop output is written as ASCII.

## What stayed on the PC
Nothing under `C:/d2lab` from this run: the drill folder and the scheduled task were removed by the script (V, `drill folder: removed`, listing empty). The pre-existing `C:/d2lab` content was not touched. The hero save of the throwaway character `Winsoak` lived inside the drill folder and went with it.

## Follow-up probe: which didle.exe lingers (V, same bundle, Windows PC, all under the lab folder, removed afterwards)
- Bundle start (4 min, S4U scheduled task), then `didle.exe stop` (exit 0, `didle: stopped` after 5 s), then the process list of the drill folder every 5 s for 2 minutes.
- Before the stop: launcher `didle.exe --console ...` (parent: the task), `didle.exe --data D tray run` (parent: the launcher), `d2dview.exe`, two `d2bot.exe`, `d2d.exe`.
- After the stop, from t+0 s to t+121 s (end of the probe) exactly one process: `didle.exe --data D tray run`, same pid and start time as before the stop, parent pid of the (gone) launcher. Launcher, viewer, bot and d2d were all gone at t+0 s.
- So it is the tray helper, not a leak. It stays by design on every platform: `cmd/didlebundle/tray_model.go` `Persistent: true` ("the tray stays when d.idle stops, so Start can be used"); the comment in main.go that says it ends with the launcher on Windows is wrong (S, to fix there). It outlives at least 2 minutes; the drill cleanup ended it (the first run's "gone on a later look" was that cleanup).
- Verdict rule: `tools/winsoak-win.ps1` and `tools/winsoak.sh` now ignore a ` tray run` command line in the after-stop check, exactly as `tools/macsoak.sh` does for Linux; any other leftover (d2d, bot, launcher, viewer) still fails. The leftover line is now logged as `PID COMMANDLINE`. The folder is always swept so the tray helper does not block its deletion.
- Re-judge of the first run: `tools/macsoak.sh --verdict-only` gives 1 to 8 PASS (5-clean-stop PASS), 9-config UNKNOWN. The single leftover in that run was one `didle.exe` of the bundle (pid line without arguments), consistent with the probe (U for that exact pid: the old log kept no command line).
