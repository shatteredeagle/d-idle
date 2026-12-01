# Windows bundle drill 3: hero folder in `data` (2026-12-01)

> status: current (card windrill3). Third run of the stand-alone bundle on the real Windows 11 test PC, after `D2D_USER_DIR=<bundle>\data` (card bundleuserdir); follows [drill 2](bundle-windows-drill2-2026-12-01.md). Tags: V = seen on the PC (how named), U = not verified. Plumbing only: the hero is a fresh Sorceress, no gameplay or fidelity result.

## 1. Setup

- PC: the owner's Windows 11 desktop over ssh (PowerShell, not admin), run 07:29 to 07:58 EST under the owner's extended permission (until 16:00). Before each stage a script checked "no game process" (only launchers were running) and CPU under 60 percent (V). The owner's session was idle.
- One folder with an ACL of Administrators and the owner only, set by SID (V `icacls`); all bundle processes at BelowNormal (V `PriorityClass` in the run log).
- Bundle: `didlepack --os windows --zip` from origin/main 8df9172ea, zip SHA-256 `d79274efff1702e22b55a5ae231947925b655abf3bf3898cfddc6c574af3fbda`, same hash after upload (V). Engine and DLLs: fork CI run 46634831605 (tag didle-line-20261201, head ecee7dc3), artifact `d2d-Windows`. Game files: the six the validator needs (840 MB), copied from the lab game folder already on the PC. `didle --check` said "game folder: ok" (V).
- No patch download was done (the lab folder already is 1.14d).

## 2. Results

| # | Item | Result | Evidence |
|---|---|---|---|
| 1 | Fresh hero lands in `data\save`, `d2d.cfg` and `d2d.log` beside it, nothing in Documents | PASS (V) | 5.5 min of play, stop with CTRL_BREAK to didle's console: didle exit 0, 0 processes after. `data\save` held `Drillthree.d2s` (clvl 2 from header byte 43), `.d2s.bak`, `.key`, `.ma0`, `.map`. `data\d2d.cfg` and `data\d2d.log` sit one level above `save`, in `data`, not inside it. `Documents\My Games\d2d` did not exist before or after. A search of the whole drill folder found `d2d.cfg` and `d2d.log` only in `data`. |
| 2 | Restart reloads the hero | PASS (V) | Second start with the same name: d2bot command line has `--d2d-class -1`, bot log `zone entry ... clvl 2` (the saved level), one hero file only, `.d2s` rewritten at the clean stop (07:39:59). |
| 3 | Decoy hero only in the old Documents folder: exit 64, nothing created | PASS (V) | A copy of the real `.d2s` placed as `Documents\My Games\d2d\save\Decoyhero.d2s`; `didle --name Decoyhero` exited 64 in 1 s with "hero Decoyhero has a saved game outside the bundle (...Documents\My Games\d2d\save or ...OneDrive\Documents... or ...data\config\d2d\save), but this launcher keeps heroes in ...\data\save. Copy ... nothing was started or created." 0 processes, 506 entries in `data` before and after, no `Decoyhero*` file anywhere in the bundle. Decoy and the `d2d` folder removed; `My Games` existed before (other games) and was left alone. |
| 4 | d2d crash loop: bounded give-up, no new hero | PASS (V), see the exit code note | A loop killed `d2d.exe` 0.7 s after each appearance (six kills at 2, 8, 20, 42, 84 and 165 s). The bot logged `supervise: d2bot exited, restarting code 6` with doubling waits (5 s up to 80 s), then `d2d dies before it starts, again and again; giving up ... times 3` and `d2bot: d2d ended during startup 3 times in a row; not trying again`. The hero file hash and the file list in `save` were unchanged: no new hero. |
| 5 | Real console close | PASS for the simulated close, U for a mouse click (V) | A scheduled task started with `/IT` in the owner's session (id 1) ran the helper; didle ran in a hidden console of that session; `WM_CLOSE` was posted to its console window from the same desktop (`PostMessage` true). 4 s later all processes were gone and the `.d2s` moved from 07:39:59 clvl 2 to 07:56:12 clvl 3 (changed). Bot log: "shutting down: finishing in town", "Bot stopped", "stopping d2d (save and quit)", "Save and Exit requested". Drill 2 lost the hero here; this is fixed. A physical click on the X is U (no one at the screen). Two earlier tries of this item failed on my own script quoting (no didle started), not on the launcher. |
| 6 | Slow-disk close-save timing | NOT VERIFIED | No safe way to slow the disk of the owner's PC without installing a filter driver or throttling tool; not attempted. |

## 3. The exit code of the give-up (finding)

After the supervisor gave up the launcher `didle.exe` exited **1**, not 6 (V: the wrapper recorded 1). The 6 is the exit code of d2bot's child, which the supervisor logs ("code 6") and which `cmd/d2bot/supervise.go` calls `exitStartup`; the supervisor itself returns that code (`return code`) when it is run directly. [standalone-windows.md](../standalone-windows.md) section 8 says only "d2bot ends with exit code 6 when d2d dies before it answers", which is true of d2bot, and the quickstart says "1 means a run failed". So 1 from the launcher is consistent with the docs and I flag nothing as a bug. Note: a user who runs `d2bot --supervise` directly sees 6; through `didle` they see 1. Also, the launcher took about 2 min 45 s to give up (backoff 5 s, 10 s, 20 s ... between the three startup deaths); it printed the d2bot sentence to the console only, so a scheduled or hidden launch shows nothing but exit 1 (the sentence is in `data\logs\d2bot.log` as well).

## 4. Other observations

- V engine memory in this run: 547 MB after 30 s, 553 MB at 3 min, 628 to 632 MB after the area change at about 6 min (same shape as drill 2).
- V second run: no `didle.log` is written (no file of that name in `data\logs`); the logs folder holds `d2bot.log` and `d2dview.log` only.
- U the zip extracts into a `didle-0.1.0` folder inside the chosen folder; the quickstart paths assume the extracted folder is the bundle (I moved the contents up one level for a short path).

## 5. Cleanup

Done at 07:58 EST: all four bundle processes (0 left, V), the scheduled task `d2drill3-t5` (deleted; `schtasks /Query` says the file is not found, V; it was missed once and deleted at the end), the whole `C:\d2drill3` folder (bundle, game copies, data, scripts, zip), the helper scripts in the user's home folder, and the per-run socket folders in `%TEMP%` (0 left). `Documents\My Games\d2d` does not exist; the other games' folders were not touched. No firewall rule, registry value or install was created (0 rules matching). No credentials, no Battle.net, no downloads.
