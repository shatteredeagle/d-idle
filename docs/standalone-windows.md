# Stand-alone app on Windows (offline parts)

> status: current (card winport, 2026-11-30). Continues [standalone-bundle.md](standalone-bundle.md) and [standalone-bundle2.md](standalone-bundle2.md); decision D2 of the [research doc](research/standalone-app-2026-11-30.md) (Linux, then Windows, then macOS). Tags: V = verified by a Linux test or a cross-compile named here, S = secondary (a doc or Microsoft documentation, named), U = unverified, needs a Windows machine. This page was written before any Windows run; its V and U tags are as of 2026-11-30. Later runs on a Windows PC (the three drills of 2026-12-01 and the 0.1.4 soak, 5.3 hours, 2026-12-03) are in [docs/probes/](probes/bundle-windows-soak-0.1.4-2026-12-03.md); hands-on checks at a Windows desktop are still pending. No d2d source or patch is in this repo.

## 1. What is proven

| Claim | Proof |
|---|---|
| `didlebundle` and `didlepack` vet and build for Windows (and vet for macOS) | V `GOOS=windows go vet ./cmd/didlebundle ./cmd/didlepack`, `GOOS=windows go build` of both, `GOOS=darwin go vet` of both |
| Layout check on Windows wants `bin/d2bot.exe`, `bin/d2dview.exe`, `d2d/d2d.exe`, no execute bit needed; the Linux names are refused there and the other way round | V `TestFindLayoutWindows` |
| `PATH` (any case) is prefixed with the library folder with `;`; `LD_LIBRARY_PATH` stays on Linux | V `TestWithLibPath` |
| Browser opener, icacls arguments, run folder without a uid, `.exe` suffix | V `TestPlatformHelpers`, `TestAclArgs`, `TestRunDirWithoutUID` |
| `JOBOBJECT_EXTENDED_LIMIT_INFORMATION` has the x64 size (144 bytes) and offsets | V `TestJobObjectLayout` (S size from winnt.h) |
| `didlepack --os windows` writes `.exe` names and puts the DLLs next to `d2d.exe`; `--zip` is deterministic (sorted, fixed 1980 time, slash names, folder entries) | V `TestAssembleWindows`, `TestWriteZip`, `TestRunFlagsZipWindows` |

Everything that calls Windows (`proc_windows.go`, `lock_windows.go`) compiled but had not run when this page was written (2026-11-30); the 2026-12-01 drills and the 0.1.4 soak then ran it on a Windows PC (V, see the probe records).

## 2. Audit: Linux assumptions and what was done

| Area | Linux today | Windows (this slice) |
|---|---|---|
| Single-instance lock | `flock` (`lock_unix.go`) | `CreateFile` with share mode 0, released by the kernel at process end (`lock_windows.go`); a sharing violation gives the same "already running" sentence. U |
| Orphan control | `Pdeathsig` SIGTERM + `Setpgid` (`proc_linux.go`) | one Job Object with kill-on-close for the launcher; each child is assigned after start (`proc_windows.go`). A grandchild forked before the assignment would escape; d2bot starts d2d late, so the window is closed in practice. U |
| Graceful stop | SIGTERM to the child | `os.Process.Signal` cannot send Interrupt on Windows. The child gets its own process group and the launcher sends CTRL_BREAK with `GenerateConsoleCtrlEvent`; Go delivers it as `os.Interrupt`, which d2bot and d2dview already handle (S `signal.NotifyContext` in both). Needs the launcher to own a console; without one the child is killed instead and the hero is not saved. U |
| Signals in the launcher | `SIGINT`, `SIGTERM` | Ctrl+C is SIGINT. Closing the console window sends CTRL_CLOSE and Windows ends the process after about 5 s, far below the 45 s grace: closing the window kills the launcher and the job then kills d2d without a save. Tell users to press Ctrl+C. U |
| Control channel | AF_UNIX socket (`d2d.sock`, tap `.ctl`) | Windows 10 1803+ has AF_UNIX and upstream d2d merged a Windows control channel (PR #488, S research doc section 5); Go's `net` "unix" works on Windows. The path limit is the same 108 (we keep 96): `%TEMP%` of a long user name can exceed it, then the launcher says so and `XDG_RUNTIME_DIR` can point to a short folder. U |
| Run folder | `$XDG_RUNTIME_DIR` or `/tmp/didle-<uid>` | `%TEMP%\didle-<hash>` (no uid on Windows) |
| Libraries | `LD_LIBRARY_PATH` with `d2d/lib` | the loader searches the exe's folder first, so `didlepack --os windows` puts the DLLs in `d2d/`; the launcher also prefixes `PATH` with `d2d/lib` when that folder exists. U |
| Token and state files | mode 0600, folders 0700 | Windows ignores the mode. After writing, `icacls <path> /inheritance:r /grant:r DOMAIN\USER:F` (folders `(OI)(CI)F`); best effort, failure is silent because profile folders are private already. The portable folder on another drive may inherit wider rights, which is why the data folder is secured too. U |
| Memory watchdog | reads `/proc` | a process snapshot (`CreateToolhelp32Snapshot`) finds `d2d.exe` below the bot and `K32GetProcessMemoryInfo` reads its working set; the policy (3 samples above `--d2d-rss-mb`, 3 GiB default) is the shared code in `watchdog.go`. UNVERIFIED on a real Windows machine: it compiles and the policy is tested on Linux with a fake snapshot. The working set is not the Linux RSS number (shared DLL pages count), so the limit may need a different default there. |
| Open browser | `xdg-open` | `rundll32 url.dll,FileProtocolHandler URL` (no shell parses the `&` of the token URL) |
| Packaging | `.tar.gz` | `.zip` (`--zip`); modes are meaningless on Windows and kept at 0755 / 0644 |
| Executable bit check | refuses a file without it | skipped; `.exe` names instead |
| Subsystem | n/a | `didle.exe` is a console program (the wizard reads stdin). Children inherit the console; `d2d.exe` should be a console or GUI build with the SDL dummy video driver, no window of its own. U |
| Atomic state file | write temp, rename | `os.Rename` replaces on Windows; fails only while another process holds the target open. U |

## 3. Runtime layout (Windows)

```
didle-0.1.0\
  didle.exe
  bin\d2bot.exe  bin\d2dview.exe
  d2d\d2d.exe
  d2d\SDL3.dll  d2d\OpenAL32.dll  d2d\zlib1.dll  d2d\bz2.dll   (names and the list: U, see below)
  licenses\  SOURCE.txt  VERSION
  data\       (created at first run; --data or DIDLE_DATA moves it)
```

The DLL list follows the Linux `ldd` of the fork build (SDL3, OpenAL, zlib, bzip2, S standalone-bundle2.md section 1). The real list and file names come from the fork's Windows CI artifact (MSVC builds may link zlib and bzip2 statically and need the VC++ runtime DLLs, or build static): take them from the artifact's own dependency list (`dumpbin /dependents d2d.exe`) and pass each as `--lib`. U until that artifact exists; the fork line has never been built with MSVC (S research doc section 5).

Assemble and pack (host can be Linux; the binaries come from CI):

```
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o OUT/in/didle.exe ./cmd/didlebundle   # and d2bot, d2dview
go run ./cmd/didlepack --os windows --out OUT/didle-0.1.0 --version 0.1.0 \
  --didle OUT/in/didle.exe --d2bot OUT/in/d2bot.exe --d2dview OUT/in/d2dview.exe --d2d OUT/in/d2d.exe \
  --lib OUT/in/SDL3.dll --lib OUT/in/OpenAL32.dll ... --licenses LICDIR \
  --d2d-repo https://... --d2d-commit <40 hex> --bot-repo https://... --bot-commit <40 hex> --zip OUT/didle-0.1.0.zip
```

## 4. SmartScreen and signing

Decision D7: no code signing for now. An unsigned `.exe` downloaded in a browser carries the Mark of the Web and Windows SmartScreen shows "Windows protected your PC"; the user picks "More info", "Run anyway". A zip extracted by Explorer keeps the mark on the files. A process that drives another through a socket and a Job Object looks like malware to heuristics, so antivirus false positives are likely (S research doc risk 3). The release page must say this in one sentence and publish the SHA-256 of the zip. Signing (and whether Smart App Control blocks it outright on a fresh Windows 11) is a later decision. U.

## 5. First-slice drill on a real Windows box

Needs Windows 10 1803 or later (AF_UNIX), a legal Diablo II 1.14d folder, and the fork's Windows `d2d.exe` with its DLLs. Record every step as pass, fail or note.

1. Unzip to a short path without spaces (`C:\didle`), then again under a long path (`C:\Users\<long name>\Downloads\...`) to see the socket path message.
2. `didle.exe --check`: bundle ok, game folder verdict printed.
3. `didle.exe --dry-run`: commands use `.exe`, tokens masked (the dry run does not print `PATH`).
4. First run in a console: wizard, game folder, hero name; start; dashboard opens in the browser (`--open`).
5. Check the socket exists in `%TEMP%\didle-*` and d2d answers (the dashboard shows frames, or `d2d.log` in `data\logs` shows the channel connected).
6. Second `didle.exe` against the same data folder is refused with the "already running" sentence; kill the first with Task Manager and the second starts (no stale lock).
7. Press Ctrl+C: log shows the bot saving first, then the tap; both exit within the grace; the `.d2s` timestamp changed. Repeat from a launcher started WITHOUT a console (Task Scheduler) and note whether the save still happens.
8. Close the console window with the X: note what happens to d2d and the save (expected: killed, no save).
9. Kill `didle.exe` from Task Manager: d2d and d2bot must be gone within seconds (Job Object).
10. `icacls data\watch.token`: only the current user listed.
11. 20 minutes of play, then quit; note d2d memory (no watchdog on Windows) and any antivirus or SmartScreen prompt, with the exact wording.
12. Zip check: SHA-256 of two `didlepack --zip` runs of the same folder match.

## 6. Not done

Windows memory sampler, signing, an installer, a console-less launcher mode (GUI subsystem with a tray), the update path (a running exe cannot be overwritten: replace on restart), macOS. Dead end considered: `cmd /c start` for the browser (shell parsing of `&` in the token URL).

## 7. Real Windows 11 re-drill (card winfix, 2026-12-01)

Tags: V = seen on the real PC (Windows 11, ssh session, the launcher started through WMI so it has its own hidden console, the drill's own Ctrl events sent by a small helper that attaches to that console). The first drill is in the windrill probe doc.

| Finding | Evidence |
|---|---|
| ROOT CAUSE of "no hero save": a console Break sent to the whole console (a user's Ctrl+Break, a script; `GenerateConsoleCtrlEvent(CTRL_BREAK, 0)`) reaches EVERY process on it, including the tap (`d2dview`) and the engine. The tap exited first, so the bot's Save and Exit dialled `d2d.sock.ctl` and got "actively refused" while the engine ran, then the 45 s grace killed the bot. Plain Ctrl+C (CTRL_C, off for the children's own process groups) was never affected | V: the unchanged main build, Break to the console: "didle gone after 44 s", bot log `d2dctl: dial ...d2d.sock.ctl: ... actively refused` while d2d still ran, no save; the same build with CTRL_C: gone after 4 s, `Winfix.d2s` rewritten |
| Fix: the tap and the engine get no console at all (`DETACHED_PROCESS`), the tap also drops Ctrl events (`D2DVIEW_IGNORE_BREAK=1`) and is ended by the launcher with a kill, after the bot (the tap holds no state) | V: Break to the console and CTRL_C both: "didle gone after 4 s", no refusal in any log, `Winfix.d2s` timestamp equals the stop time, the hero listed ("Characters: 1") and played on after a restart |
| Before the fix the engine itself died of the console Break (`exit status 0xc000013a`, STATUS_CONTROL_C_EXIT) even in its own process group: only a missing console protects it | V (first partial fix run) |
| History: before 2026-12-01 the hero save was NOT in the bundle: d2d wrote `Documents\My Games\d2d\save\<hero>.d2s` (and `d2d.cfg`, `d2d.log`) of the Windows user. Now the launcher sets `D2D_USER_DIR=<bundle>\data` (absolute) for the tap and the bot (so d2bot --managed passes it to d2d) on every OS; the fork honours it (V fork `components/userdir/userdir.hpp`, tag didle-line-20261201), so heroes live in `data\save` and a bundle folder is the whole backup | V (fork source); U on the PC: needs a Windows drill
| `watch.token` kept inherited entries: the launcher's `icacls ... DOMAIN\USER:F` failed silently because over ssh `USERDOMAIN` is `WORKGROUP` (account is `PC\user`): "No mapping between account names and security IDs". Now the ACL is set by SID with `SetNamedSecurityInfo` and a protected DACL, icacls stays the fallback; the launcher also re-secures the token after d2bot wrote it (d2bot creates it, mode 0600 means nothing on Windows) | V: before `(I)(F)` entries, after the current user `(F)` only, data folder `(OI)(CI)(F)` without `(I)` |
| `store` directory fsync failed ("sync <dir>: Access is denied"); now a no-op on Windows, file fsync kept (`internal/store/syncdir_windows.go`) | V by `GOOS=windows go vet`; U on the PC: the drill logs were not searched for the old "ledger not saved" line after the change |
| Real `LODPatch_114d.exe` download: 6,343,200 bytes, SHA-256 equals the pinned value, kept only after the check | V: `go test -c` of `cmd/didlebundle` for Windows, run with `D2_REAL_PATCH_DOWNLOAD=1` (`TestRealPatchDownload`, skipped by default): PASS in 0.5 s |
| `didle --check` needs no hero name | V on main since `bundleargs`, the quickstart and `standalone-bundle.md` agree |

Open: Task Scheduler (no console) launch, closing the console window, the wizard, a 20 minute run, a browser-downloaded zip (SmartScreen), the engine reading `D2D_DATA` patch variable with the downloaded patch. The long-path unzip is still U.

## 8. Fixes after drill 2 (card winfix2)

Tags: V = seen on the real PC, U = unverified. Evidence for the findings is `docs/probes/bundle-windows-drill2-2026-12-01.md` (branch `agent/windrill2`).

| Finding | Fix | Tag |
|---|---|---|
| A restart created a NEW level-1 hero over the saved one: `HasSave` looked only in the data folder, d2d saves to `Documents\My Games\d2d\save` | The launcher also looks in the engine's folder: the Documents folder from `SHGetKnownFolderPath` (OneDrive-redirected too), `%USERPROFILE%\Documents`, `%OneDrive%\Documents`; on macOS `~/Library/Preferences/d2d/save` (`cmd/didlebundle/savedir.go`). The name is compared without regard to case. A hero found anywhere is loaded (`--d2d-class -1`); `--class` never creates a hero over a save | V on the PC (drill 3, 2026-12-01): after a clean stop the hero file sat in `Documents\My Games\d2d\save` and a start with `--class 4` for the same name printed `--d2d-class -1` (load, not create); a wizard start then said "Hero Wfxa has a saved game and will be loaded" and the engine started |
| Since the `D2D_USER_DIR` change `HasSave` looks only in `<data>/save`. A hero found in the OLD places (Documents folders above, macOS `~/Library/Preferences/d2d/save`, `data/config/d2d/save`) and not in `data/save` is a legacy save: the launcher prints where it is and where to copy it, exits 64 and starts nothing, so no level-1 hero is created over it (`HasLegacySave`, `HasEngineSave`, `TestRunRefusesHeroInLegacyFolder`) | V offline; U on the PC (needs a Windows drill with a hero in Documents)
| No environment variable moves d2d's save folder on Windows (fork `components/userdir/userdir.hpp` reads the known folder only; Linux honours `XDG_CONFIG_HOME`, which the launcher points into `data/`) | Request for the fork: honour `XDG_CONFIG_HOME` (or a `D2D_USER_DIR`) on Windows too; then the bundle can hold the hero in `data/` and be self-contained. Not done here | S (source read) |
| After the patch download the launcher still refused the folder | A folder whose `Patch_D2.mpq` is not 1.14d is launchable when `data/patch/LODPatch_114d.exe` has the pinned SHA-256 (the engine uses it as the patch layer, V drill 2); the wizard accepts the folder right after the download. No `--ignore-version` | V on the PC (drill 3): wrong `Patch_D2.mpq` gave `wrong_version` exit 64; the piped wizard with `--offer-patch` downloaded the installer, said "The folder is accepted with the downloaded patch", then `--check` exit 0 with no `--ignore-version` and the engine ran with the patch layer |
| d2d.exe died with STATUS_NAME_TOO_LONG at a 245 character bundle folder and was restarted in silence | `didle` (start, `--check`, `--dry-run`) refuses on Windows when folder plus the longest program or DLL (`bin/`, `d2d/`) passes 255 characters. d2bot ends with exit code 6 when d2d dies before it answers; the supervisor gives up after 3 in a row (it used to restart up to 10 times an hour, backoff 5 s to 2 min) and says why (hint for 0xC0000106) | V on the PC (drill 3): bundle folder 259 characters refused (exit 64, names the file and the length), 220 characters (longest program path 249) accepted; the restart give-up is unit tests only (no real d2d crash was provoked) |
| Closing the console window killed the children before the hero was saved | Go turns CTRL_CLOSE, CTRL_LOGOFF and CTRL_SHUTDOWN into SIGTERM, so `SetConsoleCtrlHandler` in didle is not needed (V: Go runtime `ctrlHandler`; drill 2 saw "finishing in town"). d2bot sees the same event on the shared console: on Windows a SIGTERM now skips the 10 s walk home and runs Save and Exit at once (`cmd/d2bot/closeevent.go`). Windows allows about 5 s after the event: whether Save and Exit fits is U on the PC. Task Scheduler "End" is a kill and cannot be handled; Ctrl+C stays the clean stop | V on the PC (drill 3): WM_CLOSE posted to the console window of a running launcher: bot log "shutting down" then "stopping d2d (save and quit)" within 0.2 s, `.d2s` rewritten in the same second (drill 2: not at all), all processes gone about 5 s after the event. U: a mouse click on the X, a hero with a long way home |
