# Drill of the published didle-v0.1.2 bundles (2026-12-02)

> status: current (card drill012). Drill of the signed rc release `didle-v0.1.2`, both bundles, offline, no Diablo II game files. Follows [Windows drill 3](bundle-windows-drill3-2026-12-01.md). Tags: VERIFIED (how it was seen) or UNVERIFIED. Plumbing only; nothing about gameplay.

## Summary

| # | Finding | Severity |
|---|---|---|
| B1 | **`didle --update --check` and `--selftest-update` cannot work in the released bundle**: the first line of `VERSION` is `bundle 0.1.2`, the code wants `0.1.2`. Self-update is dead on both systems. | bug, blocks the update feature |
| B2 | Linux: the bundled `libSDL3.so.0` NEEDS `libsndio.so.7`, which the bundle does not ship and the ABI allow-list does not name. `d2d` fails at load on a machine without it (here: Arch). | bug on distros without libsndio |
| N1 | `libcurl.so.4` is still NEEDED by `d2d` (system library, on the allow-list on purpose). | note |
| N2 | `licenses/README.txt` (repo) describes the 0.1.0 state (Linux StormLib, libcurl "PROBLEM", OpenAL 1.25.2) and is not shipped; the Windows OpenAL32.dll reports 1.25.1, the note says 1.25.2. | doc drift |

Everything else passed: signature, checksums, licence bytes, both launchers, `d2d` on both systems fails cleanly without game files.

## 1. Download, checksums, signature

- VERIFIED: `gh release download didle-v0.1.2 --repo shatteredeagle/d-idle` into an empty folder: six files (two bundles, `SOURCE.txt`, `MANIFEST.json`, `MANIFEST.json.sig`, `SHA256SUMS`). `sha256sum -c SHA256SUMS`: all four files OK. The bundle hashes equal the ones inside `MANIFEST.json` (`e523308b...` Linux, `56b20e4b...` Windows) and the zip hash was the same after copying to the Windows PC.
- VERIFIED: `go run ./release/didlesign verify -pub internal/didleupdate/pubkeys/container-current.pub -in MANIFEST.json -sig MANIFEST.json.sig` printed `ok: signature and schema-2 manifest`, exit 0. Manifest: version 0.1.2, seq 3, channel rc, `min_updatable_from` 0.1.0, source tags `didle-v0.1.2` and `didle-line-20261202`.
- VERIFIED: `SOURCE.txt` in the release and in both bundles are byte equal (cmp); `VERSION` in both bundles names d2d commit 708d1213 and bot commit 69e6f08e (the tag's commit).

## 2. Licence texts (both bundles)

- VERIFIED (`cmp` of every file in `licenses/` against `release/licenses/`): all 13 files are byte-equal in both bundles (bzip2, CLI11, crashpad, FFmpeg 2.1 and 3.0, Go, GPL-3.0, OpenAL Soft, SDL3, sentry-native, StormLib, zlib, zlib-1.3.1).
- VERIFIED: the bundles contain no `README.txt` (the repo's `release/licenses/README.txt` is removed by the workflow, as it says). That note names every other file, and each exists in both bundles; nothing is missing. It names no file for the three Microsoft DLLs ("(none)", by design).
- N2, VERIFIED by reading it against the bundles: the note is stale for 0.1.2. It still says Linux `d2d` links `libstorm.so.9` dynamically (now static, the bundle's `d2d` NEEDED list has no libstorm; `StormLib-MIT.txt` still ships and is correct), has a "PROBLEM" paragraph about libstorm/libcurl, and says the Windows OpenAL is 1.25.2 (the DLL's file version is 1.25.1; the licence text is the same for both tags per the note). It is not shipped, so no user sees it.

## 3. Linux (hidden, no display, nice 19, `tools/agentrun.sh`)

Run on the lab worker, extracted into an empty scratch folder, `HOME` pointed at an empty folder, `DISPLAY` unset, `SDL_VIDEODRIVER=dummy`.

| Command | Result |
|---|---|
| `didle --version` | `didle 0.1.2 (bot commit 69e6f08e...)` (VERIFIED) |
| `ldd` of `d2d` (RPATH `$ORIGIN/lib`) | every NEEDED resolves except what is below; libcurl, libstdc++, X11, asound, pipewire come from the system (VERIFIED) |
| `ldd` of the four bundled `.so` | `libSDL3.so.0` -> `libsndio.so.7 => not found` (B2). `libopenal`, `libz`, `libbz2` clean. Highest GLIBC symbol 2.38, GLIBCXX 3.4.32 (objdump -T). Go binaries: static. |
| `didle --selftest-update 0.1.2` | `self-test: VERSION is "bundle 0.1.2", expected "0.1.2"`, exit 1 (B1) |
| `didle --update --check` | `this is a development build (version "bundle 0.1.2"); only a released bundle can update itself`, exit 64 (B1) |
| `didle --check` | `missing: the game folder; pass --game ...`, exit 64 |
| `didle --check --game <empty folder>` | `game folder: resurrected (No Diablo II archive (.mpq) files ...)`, exit 64. The launcher never got as far as its library check; whether it would name libsndio is UNVERIFIED (see B2). |
| `d2d/d2d --help` as shipped | `error while loading shared libraries: libsndio.so.7: cannot open shared object file`, exit 127 (B2, a loader error, not a clean message) |
| same with a throwaway stub `libsndio.so.7` outside the bundle | `--help` exit 0; `--data <empty folder>` -> `[ERROR] --data ...: no d2data.mpq there`, exit 1 (clean). `d2d` wrote only `log`, `save/`, `screenshots/` under the user dir. |

Root cause of B1 (VERIFIED by running the fix): `cmd/didlebundle/update.go` `installed()` and `internal/didleupdate/adapter_env.go` read the first line of `VERSION` as the version, and `didlepack` writes `VersionText` as `bundle <ver>\nd2d-commit ...\nbot-commit ...` (`cmd/didlepack/pack.go:169`). `selfupdate.ParseVersion("bundle 0.1.2")` fails. A copy of the bundle with line 1 of `VERSION` set to `0.1.2`: `--selftest-update 0.1.2` exits 0 and `--update --check` prints `no release found; didle 0.1.2 is the newest you can have` (the rc feed works over the network; the channel stays hidden as expected). The same two readers exist in the swap (`swap.go versionOf` compares line 1 with the manifest version), so an update from 0.1.2 would fail even once the check passes. Fix options: write line 1 as the bare version in `VersionText` (then the readers need no change; the 0.1.2 bundles stay broken until the next release) or make the readers strip a `bundle ` prefix (fixes installed 0.1.2 bundles too). A release bump is needed either way.

Root cause of B2: the Ubuntu-built `libSDL3.so.0` in `d2d/lib` has NEEDED `libsndio.so.7`. `release/fork-pins.json` `linux_abi.system_libs` checks only `d2d`'s own NEEDED, not the bundled libraries', so the release check passed. Fix options: add `libsndio.so.7` to the launcher's hints (`cmd/didlebundle/libcheck.go` already reads the bundled `.so` NEEDED lists; add the package hint) and name it in the docs, or ship it, or build SDL3 without sndio. UNVERIFIED: whether Debian 13's `libsdl3-0` pulls `libsndio7.0` in automatically (S: believed yes; not checked).

## 4. Windows (the owner's PC, over ssh)

Run 00:26 to 00:30 EST inside the allowed window. Before: no game process (only Battle.net, Epic and Steam launchers), CPU 0 percent (VERIFIED). One folder `C:\d2drill012` with an ACL of Administrators and the owner only (`icacls`), every process started at BelowNormal (VERIFIED by setting it after start; the commands lasted under a second). The zip's SHA-256 matched after upload.

| Command | Result |
|---|---|
| `didle.exe --version` | `didle 0.1.2 (bot commit 69e6f08e...)` |
| `--selftest-update 0.1.2` | `VERSION is "bundle 0.1.2", expected "0.1.2"` (B1) |
| `--update --check` | exit 64, "development build (version "bundle 0.1.2")" (B1) |
| `--check` without game | exit 64, "missing: the game folder" |
| `--check --game <empty folder>` | "game folder: resurrected (No ... .mpq files ...)", exit 64 |
| `d2d.exe --help` | exit 0 (all imports resolved) |
| `d2d.exe --data <empty folder>` | `[ERROR] --data ...: no d2data.mpq there`, exit 1 (clean) |
| `d2bot.exe --help` | prints usage |
| Copy with `VERSION` line 1 = `0.1.2` | `--selftest-update` ok, `--update --check` "no release found; didle 0.1.2 is the newest you can have" (confirms B1 on Windows) |

Microsoft runtime DLLs (the three: `msvcp140`, `vcruntime140`, `vcruntime140_1`, file version 14.52.37029.0):
- The PC HAS the Visual C++ redistributable installed system-wide (VERIFIED, registry `VC\Runtimes\x64` Installed 1, v14.51.36247, plus the "Visual C++ v14 Redistributable (x64)" package and the same DLLs in System32), so "starts on this machine" alone proves nothing about a machine without it.
- What was shown instead (VERIFIED): (a) a copy of `d2d\` with the app-local `msvcp140.dll` replaced by a text file exits with -1073741521 (0xC000012F, the loader's bad-image status) - so the loader took the app-folder copy and not System32's (a System32 copy would have run); (b) the bundle's own three DLLs load and `d2d.exe --help` exits 0; (c) with the three removed, the same exe also exits 0 only because System32 has the redist. Not shown: a run on a machine with no redist at all (UNVERIFIED; needs a clean VM or a Windows Sandbox). Version note: the bundled runtime (14.52) is newer than the PC's (14.51); Windows takes the app-folder copy, so that is what ran.
- UNVERIFIED: which modules the process had mapped (a poll of the module list of a process that lives under a second caught nothing).
- Other imports of `d2d.exe` (the Windows-only ones, `SDL3.dll`, FFmpeg DLLs, `StormLib.dll`, `OpenAL32.dll`, `bz2.dll`, `libz.dll`) were all in the zip and the exe started, so no import is missing (VERIFIED by exit 0 of `--help`).
- Direct `d2d.exe` runs (not through `didle`) create `Documents\My Games\d2d` (d2d.log, save, screenshots); I removed it afterwards (it did not exist before: created 00:27, my run). Through `didle` the hero lands in the bundle's `data` (drill 3).

## 5. Cleanup

Windows: `C:\d2drill012` (zip, extraction, copies), `Documents\My Games\d2d`, the helper scripts in the home folder removed; 0 bundle processes, 0 temp folders (VERIFIED by a check script). No firewall rule, registry value, install or download other than `--update --check` asking the public release feed. Linux: everything lived in the scratch folder (removed) and the agent registry has nothing of this card; no display window opened. `didle --update --check` on a patched copy contacted the release feed (read only).
