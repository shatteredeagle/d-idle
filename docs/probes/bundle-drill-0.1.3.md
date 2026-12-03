# Drill of the draft didle-v0.1.3 bundles (2026-12-02)

> status: current (card drill013). Drill of the draft (unpublished) release `didle-v0.1.3`, both bundles, offline, no Diablo II game files. Repeats [the 0.1.2 drill](bundle-drill-0.1.2.md) and checks its two fixes. Tags: VERIFIED (how it was seen) or UNVERIFIED. Plumbing only; nothing about gameplay.

## Summary

| # | Result |
|---|---|
| B1 (VERSION first line) | FIXED on both systems. |
| B2 (libsndio) | FIXED on Linux. `d2d --help` runs with no stub. |
| New: N3 | The manifest note says "Linux bundle needs glibc 2.41"; the real floor of the shipped ELFs is glibc 2.38 (the 2.41 is the CI gate's pin). Wording only. |
| New: N4 | The Windows `SOURCE.txt` differs from the release-level one (file names with `.exe`, `d2d/` instead of `d2d/lib/`); the Linux one is byte-equal. The 0.1.2 drill said "byte equal" for both. Looks intended (per-OS text), not a bug; UNVERIFIED that it is intended. |
| N1, N2 | libcurl still NEEDED by `d2d` (allow-listed). `release/licenses/README.txt` was not re-checked for the 0.1.2 drift (not shipped). |

No bug found in the bundles.

## 1. Download, checksums, signature

- VERIFIED: `gh release download didle-v0.1.3 --repo shatteredeagle/d-idle` into a fresh empty folder: six files (two bundles, `SOURCE.txt`, `MANIFEST.json`, `MANIFEST.json.sig`, `SHA256SUMS`). `sha256sum -c SHA256SUMS`: all four OK. Both bundle hashes equal the ones in `MANIFEST.json` (`2bb2e867...` Linux, `2683f0ad...` Windows); the zip's SHA-256 was the same on the Windows PC after upload.
- VERIFIED: `go run ./release/didlesign verify -pub internal/didleupdate/pubkeys/container-current.pub -in MANIFEST.json -sig MANIFEST.json.sig` printed `ok: signature and schema-2 manifest`, exit 0. Manifest: version 0.1.3, seq 4, channel rc, `min_updatable_from` 0.1.0, source tags `didle-v0.1.3` and `didle-line-20261203`.
- VERIFIED (`cmp`): `SOURCE.txt` of the release equals the Linux bundle's. The Windows bundle's differs in three lines (see N4). `VERSION` in both bundles names d2d commit cbd04ef7 and bot commit c973a32e, equal to `SOURCE.txt` and `release/fork-pins.json`.

## 2. B1: VERSION and self-update

- VERIFIED (cat -A on both bundles): line 1 of `VERSION` is `0.1.3`, then `d2d-commit ...` and `bot-commit ...`.
- VERIFIED, Linux and Windows: `didle --version` prints `didle 0.1.3 (bot commit c973a32e...)`; `didle --selftest-update 0.1.3` exit 0; `didle --update --check` prints `no release found; didle 0.1.3 is the newest you can have`, exit 0 (asks the public release feed, read only; the draft is not visible there, as expected).
- UNVERIFIED: a real update from 0.1.3 to a later release (none exists; the swap reader `versionOf` reads the same line 1, so S: it works).

## 3. B2 and Linux ABI (this box = the lab worker, nice 19, `tools/agentrun.sh`, `DISPLAY` empty, `SDL_VIDEODRIVER=dummy`, `HOME` an empty folder)

Capacity checked first (idle + nice about 65 percent).

- VERIFIED (`readelf -d`): no NEEDED of `d2d` or of the four shipped `.so` is `libsndio` (`strings` finds no `libsndio` in `d2d` either). `libSDL3.so.0` NEEDS only `libm`, `libc`. `d2d` NEEDS libSDL3, libopenal, libz, libbz2 (bundled via RPATH `$ORIGIN/lib`) and libcurl, libstdc++, libm, libgcc_s, libc, ld-linux (system). `libopenal` NEEDS libstdc++, libm, libgcc_s, libc. No libstorm.
- VERIFIED: `ldd` of `d2d` and the bundled libs: nothing "not found" on this box, so the old libsndio failure is gone. (`libcurl.so.4` is present here; a machine without it was not tried, so whether the launcher's library check names libcurl is UNVERIFIED. `cmd/didlebundle/libcheck.go` has a hint table that includes `libcurl.so.4` and, still, `libsndio.so.7`, S by reading.)
- VERIFIED, no stubs: `d2d/d2d --help` exit 0, prints the usage. `d2d --data <empty folder>` -> `[ERROR] --data ...: no d2data.mpq there`, exit 1 (clean).
- VERIFIED: `didle --check` without game: exit 64 "missing: the game folder"; with an empty folder: "game folder: resurrected (No Diablo II archive (.mpq) files ...)", exit 64.
- Go binaries `didle`, `bin/d2bot`, `bin/d2dview`: statically linked (`file`).
- Minimum glibc and C++ ABI (VERIFIED by `readelf -V` and `objdump -T`, maxima over the file):

| File | glibc | GLIBCXX | CXXABI |
|---|---|---|---|
| `d2d/d2d` | 2.38 | 3.4.32 | 1.3.15 |
| `lib/libopenal.so.1` | 2.38 | 3.4.29 | 1.3.15 |
| `lib/libSDL3.so.0` | 2.38 | none | none |
| `lib/libbz2.so.1.0` | 2.4 | none | none |
| `lib/libz.so.1` | 2.14 | none | none |

  So the bundle needs glibc 2.38 or newer and libstdc++ with GLIBCXX 3.4.32 (GCC 13.2 era) or newer. The manifest note and `fork-pins.json` (`max_glibc` 2.41, `max_glibcxx` 3.4.33) are the gate's ceiling, not the real floor (N3): both are within the pin. Not run on an older distro (UNVERIFIED that it starts on glibc 2.38 to 2.40).
- Libraries in the bundle are mode 0644 (not executable); the loader does not need the bit (VERIFIED by the run).

## 4. Licence texts (both bundles)

- VERIFIED (`cmp` of every file of `release/licenses` on main against each bundle's `licenses/`): 13 of 13 files byte-equal in both bundles (bzip2, CLI11, crashpad, FFmpeg 2.1 and 3.0, Go, GPL-3.0, OpenAL Soft, SDL3, sentry-native, StormLib, zlib, zlib-1.3.1). The bundles ship no `README.txt` (the repo's note is removed by the workflow). 13 files in each `licenses/` folder, no extra.
- VERIFIED by reading `release/licenses/README.txt`: every file it names exists in both bundles; nothing missing. It names no file for the three Microsoft DLLs ("(none)", by design; the owner still has to confirm the Redist terms, U as before).

## 5. Windows (the owner's PC, over ssh)

Run 08:05 to 08:07 EST inside the allowed window (until 16:00). Before: no game process (only Battle.net, Epic and Steam launchers), CPU 6 percent (VERIFIED). One folder with an ACL of Administrators and the owner only (`icacls` output checked), the script at BelowNormal, every command under a second. `D2D_USER_DIR` pointed into the folder so nothing was written to Documents.

| Command | Result |
|---|---|
| `didle.exe --version` | `didle 0.1.3 (bot commit c973a32e...)` |
| `--selftest-update 0.1.3` | exit 0 (B1 fixed) |
| `--update --check` | `no release found; didle 0.1.3 is the newest you can have`, exit 0 (B1 fixed) |
| `--check` / `--check --game <empty>` | exit 64, same messages as Linux |
| `d2d\d2d.exe --help` | exit 0 |
| `d2d\d2d.exe --data <empty>` | `no d2data.mpq there`, exit 1 |
| `bin\d2bot.exe --help` | usage, exit 0 |

DLL versions (VERIFIED, file properties): the three Microsoft DLLs 14.52.37029.0; OpenAL32.dll 1.25.1; SDL3.dll 3.4.16; libz.dll 1.4; FFmpeg DLLs 63.1.101 / 61.1.101 / 10.1.101 / 7.1.101.

Visual C++ runtime:
- The PC still has the redistributable installed system-wide (VERIFIED: registry `VC\Runtimes\x64` Installed 1, v14.51.36247; "Visual C++ v14 Redistributable (x64) and (x86) 14.51.36247"; the three DLLs in System32, 14.51). So a plain start proves nothing about a machine without it.
- VERIFIED (a): a copy of `d2d\` with the app-local `msvcp140.dll` replaced by a text file exits -1073741521 (0xC000012F, bad image), so the loader prefers the app-folder DLL over System32's. (b) The same copy with the three Microsoft DLLs removed exits 0, but only because System32 has them.
- UNVERIFIED: that the bundle runs on a PC with no VC++ redistributable at all. The system-wide redist still hides that question; it needs a clean VM or Windows Sandbox.

## 6. Cleanup

- Windows: `C:\d2drill013` (zip, extraction, copies), my helper scripts and the uploaded zip in the home folder removed; 0 didle/d2d/d2bot/d2dview processes; `Documents\My Games\d2d` does not exist. Two other scripts in the home folder and a temp GUID folder are not mine and were left. No firewall rule, registry value, install or download except `--update --check` asking the public release feed.
- Linux: every process ran through `tools/agentrun.sh drill013` (TTL 300, exited by itself); extracted bundles, fresh download folder and `HOME` removed at the end; `tools/agentreap.sh --list` shows nothing of this card.
