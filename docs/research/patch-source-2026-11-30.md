# Where the 1.14d patch comes from (opt-in download)

> status: research for user decision D4/D5 (2026-11-30), card patchsrc (TASK-1412). Docs only: no Go change, no game run, nothing pushed or posted. Target: classic 1.14d, not D2R. Follows `docs/research/standalone-app-2026-11-30.md` section on the optional Blizzard download. Nothing Blizzard-owned is kept or committed; the two installers below were fetched once to a scratch directory, hashed and inspected, then discarded.

Tags: V = fetched or run today (2026-11-30), S = secondary source, U = unverified.

## Answer in one table

| Item | LoD patch (the one we need) | Classic-only patch |
|---|---|---|
| URL | `http://ftp.blizzard.com/pub/diablo2exp/patches/PC/LODPatch_114d.exe` | `http://ftp.blizzard.com/pub/diablo2/patches/PC/D2Patch_114d.exe` |
| Size | 6,343,200 bytes | 10,671,384 bytes |
| SHA-256 | `5ee5b6f09c338324db14ea3ec03a4b8a9b36e4eea249bb12f1fb592558d6434d` | `eea16f314fc7b806eb797c39774fa7b36a080bda11f85a1bafae68c03e9e07d1` |
| Last-Modified | Fri, 02 Mar 2018 22:14:14 GMT | Fri, 02 Mar 2018 22:13:50 GMT |
| Status | V 200, Range supported, hash matches the constant in `internal/launch/download.go` | V 200, Range supported |

All V (own `curl -I` and full download, `sha256sum`). The LoD hash and size equal `PatchURL`, `PatchSHA256`, `PatchSize` in `internal/launch/download.go` (V read), so the existing pin is still correct today. The classic-only file is not needed: the bot targets Lord of Destruction (the 1.14d tables d2d reads are in the LoD patch, section 3), and a LoD install already contains classic. Recommendation: pin only the LoD file; list the classic one as a known-good alternative, not a fetch target.

## 1. The server

- V Plain HTTP only. `https://ftp.blizzard.com/...` fails certificate verification (curl exit 60): the TLS endpoint presents a `*.cloudfront.net` certificate that does not name `ftp.blizzard.com`. So the transport gives no integrity; the pinned SHA-256 is the only integrity check and must be mandatory (the existing `Fetch` refuses a download without one, V read).
- V Headers: `HTTP/1.1 200 OK`, `Content-Type: application/x-msdownload`, `Accept-Ranges: bytes` (a `Range: bytes=0-99` request also answered 200, V), `Server: AmazonS3`, `Via: CloudFront`, `ETag: "8f8e78966fbfdc67438262464baa1516"` for the LoD file (single-part MD5-style ETag), `x-amz-storage-class: STANDARD_IA`. No redirect (V: no `Location`).
- V Directory listing is denied (`AccessDenied` XML on the folder URLs), so a downloader must use the exact file URL, never discover.
- V Stable for years: both files carry `Last-Modified` 2018-03-02 and still answer in 2026. Not a promise (U); Blizzard may retire it. Design for failure: the button must degrade to "download it yourself and point to the file".
- V Other names on the same path: `LODPatch_114a.exe` (4,536,360 bytes), `LODPatch_114b.exe`, `LODPatch_114c.exe` and `LODPatch_113c.exe` answer 200; `LODPatch_114.exe`, a Mac zip guess and the dist.blizzard.com edgesuite host do not (403/404). Older patches are served, so the URL must be pinned by hash, not by "whatever answers 200".
- S Danjb1/d2-versions README names the same LoD URL: https://github.com/Danjb1/d2-versions (not fetched in full; the search snippet quoted it).
- No UA spoofing was used; plain `curl` default agent worked.

## 2. How the patch is packaged

V (inspected the downloaded bytes): a 32-bit Windows GUI stub plus an appended MPQ archive. Not InstallShield, not Inno, not a zip/cab.

- The stub is `PrePatch.exe` (PE resource name; 7-Zip reports `Type = PE`, file version 2.70.0.0, x86, 110,592 bytes of code). Its strings include `d2exp.mpq;d2char.mpq`, `Patch_D2.mpq` and `Diablo II Expansion` (V `strings`). 7-Zip cannot list it as an archive.
- At byte offset 167,936 (0x29000) of both files there is a real MPQ v1 header: magic `MPQ\x1a`, header size 32, format version 0, block-size shift 3 (V hex dump and parse). Parsed with the `mpyq` Python module on the tail copy (offset 0x29000 to end): LoD file has 2048 hash entries and 227 block entries (226 hashed files, locale 0 only); classic file has 1165 blocks. The header's `archive_size` (6,169,139 for LoD) is slightly under the true tail length, as normal for a patch stub.
- The payload files are stored with flags `0x80030200` (exists, zlib/PKWARE compressed, encrypted with fix-key). The `(listfile)` is present, encrypted and PKWARE-compressed (method byte 0x08). I decrypted its sector table and found PKWARE (DCL) compression; I did not write a PKWARE decoder, so the full file list is U. Names resolved by hash lookup (V): `Game.exe` (3,618,816 bytes uncompressed, 2,115,785 stored), `binkw32.dll`, `SMackw32.dll`, `ijl11.dll`, `BNUpdate.exe`, `Patch.txt`, plus flat (no directory) names of tables and strings such as `patchstring.tbl` (52,360 bytes), `CompCode.txt`, `Levels.txt`, `Skills.txt`. So the installer carries the 1.14 `Game.exe` and the changed data tables as individual files.
- `Patch_D2.mpq` is NOT a member of the payload (hash lookup of that name finds nothing, V). The stub therefore builds or updates `Patch_D2.mpq` in the install folder from the data members (U: mechanism inferred from the stub strings and from the sizes, 5,727,413 bytes for the finished `Patch_D2.mpq` vs 6.1 MB payload, V sizes). Consequence: the hash we pin for `Patch_D2.mpq` (`cmd/d2dsetup/tables.json`) is of the patcher's output and cannot be derived from the installer without running the patcher or reimplementing it.

## 3. Applying it on Linux without a Windows installer

Two different needs; the card's slice should pick the first.

1. **Do not apply it. Read it.** The engine d2d treats the installer itself as an MPQ stack member: `open_game_data` uses an explicit `patch =` (config) or `D2_PATCH_INSTALLER`, else `patch_d2.mpq`, else `LODPatch_114d.exe` (V `docs/research/custom-items.md` line 64 citing `gamedata_load.cpp`), and upstream PR #831 made the installer next to the MPQs win over a stale `patch_d2.mpq` (V fetched via the GitHub API: https://github.com/psi29a/d2decomped/pull/831, state closed, merged). That is consistent with section 2: StormLib opens an MPQ appended to an exe. So for the d2d route (the bot's route) a downloaded `LODPatch_114d.exe` placed in the game folder, or named in `patch =`, is enough. No extraction, no Wine. U for our own stack: whether the bot's `internal/data` can read tables from the installer (the earlier doc already flags this gap); a Go MPQ reader would need to skip the PE stub and handle PKWARE + zlib + encryption, which is a bounded amount of work (U, the reader exists for the three big MPQs; whether it handles an offset header is unchecked).
2. **Produce a real `Patch_D2.mpq` and a 1.14d `Game.exe` (needed only for the original game, not d2d).** The practical Linux route is the existing one in `docs/launch.md` (prefix, run the installer under Wine, `patch-apply` is interactive, version flips to 1.14.3.71, V read of the doc; the patcher reads `InstallPath` from the registry and has no known silent switch, U). A pure-Go reimplementation of the stub's merge into `Patch_D2.mpq` is possible in principle (MPQ writer) but its exact output (and thus the pinned `Patch_D2.mpq` hash) is unverified, so it is not recommended. I found no community unpacker that claims to emit a byte-identical `Patch_D2.mpq` (searched; U). The Phrozen Keep thread "MPQ Listfile - Diablo 2 LoD all versions + installers" reports extracting `Patch_D2.mpq` from 1.14d, S: https://d2mods.info/forum/viewtopic.php?t=65218 (not fetched in full).

## 4. Files produced and version proof

- After the original patcher runs: `Patch_D2.mpq` (5,727,413 bytes on the owner's 1.14d install, V `cmd/d2dsetup/tables.json`), and `Game.exe` with file version 1.14.3.71 (V `internal/launch/pe.go`, `docs/launch.md`). The installer's own `Game.exe` member is 3,618,816 bytes uncompressed (V above); I did not decrypt it to read its version resource (U, would settle the claim without Wine).
- For the d2d route the verification is: sha256 of the downloaded file equals the pin. Nothing else to prove.

## 5. Languages and editions

- The installer payload has locale 0 (neutral) entries only (V, all 226 hash entries), carries English-looking `Patch.txt` and a single `patchstring.tbl` (V names, content not read). The same URL is the one every community guide gives for all LoD installs (S, snippets), and Blizzard's server has one `LODPatch_114d.exe`, not per-language files (V: language-suffixed guesses were not probed; the folder cannot be listed, so a per-language sibling cannot be ruled out, U).
- Pins today: `cmd/d2dsetup/tables.json` and the identical copy `cmd/didlebundle/gamefiles.json` (on branch `agent/bundle2b`, V read; not yet on main when this was written) hold ONE `patch_sha256` (`531bad76...c607`) and one `size_1_14d` per MPQ, all taken from the owner's own English install on 2026-11-06 (V read). They do not cover other languages, other 1.14d builds (e.g. a copy re-patched by a distributor), or a 1.14d `Patch_D2.mpq` rebuilt by a different patcher run (U). The earlier doc's weak-spot note stands: the `unconfirmed` verdict must let the user continue.
- The pin that matters for the downloader is different from that one: the pin of the installer (`5ee5b6f0...`), which this doc verified. The two pins answer different questions (is this the vendor file; is this install already 1.14d).
- Classic-only edition: `D2Patch_114d.exe` exists (V) but a classic-only install lacks `d2exp.mpq`/`d2char` expansion data the bot requires, so patching classic-only is out of scope (card question for the user if friends have classic-only folders: U).
- D2R is a different product with its own CASC files; there is no 1.14d patch for it (flagged, D2R-only facts not used here).

## 6. What the downloader slice needs

1. Constants: the LoD URL, size 6,343,200 and SHA-256 above, in one table (`internal/launch/download.go` already has them; keep it the single owner). Pin the classic file only if the user wants it.
2. Plain `http` client with an explicit scheme allowance (https is not available for this host), Range resume, hash check before the atomic rename (all exist in `Fetch`); the hash is mandatory and a mismatch deletes the file (V read).
3. The button is opt-in and shows the host, the exact URL, the size and "no key, no Battle.net". No telemetry, no retries in the background, no fetch at startup.
4. On 403/404/timeout: show "download it yourself from the vendor and choose the file", never a mirror. Never copy the file anywhere public, never put it in releases, bundles or the repo; keep it in the user's game folder next to the MPQs (where d2d looks first, section 3).
5. Verify by hash only; a 200 with the wrong body is an error. Do not parse the PE or the MPQ in the downloader.
6. Open: whether `internal/data` (the bot's own table reader) can read the installer (U, section 3); whether the user wants to support classic-only folders; whether to read `Game.exe` version from the payload to prove 1.14d without Wine (needs a PKWARE+decrypt reader, U).

## Reproduce (read-only)

```
curl -sI http://ftp.blizzard.com/pub/diablo2exp/patches/PC/LODPatch_114d.exe
curl -s -o lod.exe http://ftp.blizzard.com/pub/diablo2exp/patches/PC/LODPatch_114d.exe && sha256sum lod.exe
dd if=lod.exe of=lod.mpq bs=4096 skip=41   # MPQ tail; parse with any MPQ library
```
