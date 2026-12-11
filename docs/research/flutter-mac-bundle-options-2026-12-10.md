# Flutter in the Mac bundle: symlinks, BUILD stamp, architecture (2026-12-10)

> status: research, docs only (card flutmac). Follows [native-ui-mac-bundle-2026-12-10.md](native-ui-mac-bundle-2026-12-10.md) (branch agent/macbundle). Tags: V = read in this repo at the cited line; S = secondary or from Apple/Flutter behaviour I know but did not fetch; U = unverified. No Mac, no game, nothing built. The Flutter docs page I tried (docs.flutter.dev macOS building) returned only navigation text via curl, so every Flutter bundle fact is S/U.

## Findings that change the question

1. The updater's tar extractor refuses symlinks (V `internal/didleupdate/extract.go:269-274`: only `TypeDir` and `TypeReg` pass, `default` refuses with "links ... not allowed"; the zip twin refuses `os.ModeSymlink` at `extract.go:332-333`). Test: `TestExtractLinksAndDevices` (V `extract_test.go:171`).
2. The launcher's own copy (app to working folder) already keeps relative in-bundle symlinks and refuses absolute or `..` targets (V `cmd/didleapp/install.go:213-237`, test `install_test.go:31,69` builds a dylib symlink and checks it is kept). So only the UPDATE extractor is stricter than the install path. Do not confuse with `internal/setup/steps.go:504`, a different `copyTree` for game-file copies that also refuses links; irrelevant here.
3. Every top-level entry of an update archive must be in `programItems` (V `extract.go:35-37,108-114`; `data` is refused outright). A Flutter UI must live under an existing item (for example `bin/`) or the list gains one name (also read by the swap journal, `journal.go:81`).
4. The Mac archive is built by `cmd/didlepack --os darwin --tar` (V `cmd/didlepack/main.go:6,42`); notarization needs a zip, produced by `ditto -c -k --keepParent` which keeps symlinks (V `tools/macsign.sh:98-100`). So signing and notarizing already handle symlinks; only the update-extract step does not.
5. Updates never pass a browser, so quarantine does not apply (V comment `darwin_extract_test.go:1-8`, itself S). The working copy lives outside the signed .app, so what matters after an update is whether macOS will load the files, not whether Gatekeeper reassesses a seal.

## Flutter macOS layout (S/U)

`flutter build macos --release` yields `build/macos/Build/Products/Release/<name>.app` (S). Inside: `Contents/MacOS/<name>`, `Contents/Frameworks/FlutterMacOS.framework` (versioned: `Versions/A/...`, plus symlinks `Versions/Current -> A`, `FlutterMacOS -> Versions/Current/FlutterMacOS`, `Resources -> Versions/Current/Resources`), `Contents/Frameworks/App.framework` (same shape, the AOT snapshot) and plugin frameworks (S). Versioned frameworks need those symlinks: Apple's code signing treats a "deep" bundle with the symlink structure as the sealed form, and a flattened framework fails `codesign --verify --strict` ("bundle format is ambiguous" / unsealed contents) (S; Apple TN2206 and the Bundle Programming Guide). Notarization requires every nested Mach-O signed with Developer ID, hardened runtime and a secure timestamp (S, Apple notarization docs); `macsign.sh` signs bare binaries one by one (V `macsign.sh:175-177`) and would need an `--deep`-free inside-out pass over the frameworks, then the outer app (S: sign innermost first).

Universal: `flutter build macos` builds for the host arch by default; a universal app is produced with the Xcode `ARCHS`/`ONLY_ACTIVE_ARCH=NO` settings (S/U; Flutter docs mention universal builds for release, unconfirmed here). The current app ships arm64 only: Go launcher built `GOOS=darwin GOARCH=arm64 CGO_ENABLED=0` (V `macapp.sh:66-67`), and `LSMinimumSystemVersion 15` Apple silicon only (V macbundle doc line 59, citing release/macos/Info.plist.in). A Flutter arm64 build on the lab M4 matches the shipping app. No universal work is needed (V by the arm64-only decision; U that Flutter has no extra arm64-only gotcha).

## (1) Options to ship Flutter without symlinks in the update archive

| Option | What | Verdict |
|---|---|---|
| (a) tar.gz keeps symlinks; teach the extractor safe in-bundle relative symlinks | `TypeSymlink` entries admitted under a strict rule | Chosen |
| (b) UI as its own signed zip with a manifest entry | separate asset | Still needs symlinks inside the zip, so the extractor problem returns; adds a second manifest asset, a second swap unit, version skew between bot and UI. Rejected. |
| (c) flatten the frameworks | copy `Versions/A/*` up, drop the links | Breaks Apple sealing (see above); an unsealed framework will not notarize, and Gatekeeper/dyld library validation can refuse it (S). Not supported by Apple's signing. Rejected. |
| (d) first-run download of the UI | fetch the UI on first launch | Adds a network fetch to an app whose rule is that didle never downloads by itself (V `docs/standalone-update.md:5`), a new trust path outside the signed manifest, and breaks offline install. Rejected. |

### Why (a), and the attack the refusal prevents

Reasons: it is the smallest change (one `case` plus a validation function), the install path already does the same thing (V `install.go:229-237`), the manifest already signs the whole archive so the link targets are covered by the signature (S per the macbundle doc: manifest covers whole archives), and signing/notarizing already keep links.

The refusal prevents the classic tar attacks: (i) a symlink entry `bin/x -> /etc/..` followed by a regular file `bin/x/evil` that the extractor writes through the link, escaping the destination (zip-slip via symlink); (ii) a link pointing outside, later read or overwritten by the swap or the launcher; (iii) a hard link to an arbitrary host file (stays refused). The path checks in `cleanName` (V `extract.go:62-115`) stop `..` in entry names but cannot see through a link on disk.

Minimal safe rule (proposal, U until built):
- Accept `tar.TypeSymlink` only; hard links, devices and fifos stay refused; zip stays refused (the Mac archive is tar.gz, V `didlepack`).
- Target must be non-empty, relative, free of NUL, backslash and drive letters, and `path.Join(path.Dir(name), target)` must stay inside the wrapper (no result starting with `..`, no absolute), and its first segment must be in `programItems`.
- Never follow on write: the extractor writes with `os.OpenFile`/mkdir under `t.dst`; add a check in `admit` that no existing ancestor of a new entry is a symlink (track a `links` set like the existing `seen` map, V `extract.go:147-170`), so `bin/x/evil` after link `bin/x` is refused ("parent path is a link"). Create links last or with `os.Symlink` only after the whole archive validated, and count each toward `MaxEntries`.
- Windows and Linux extraction: keep refusing (only darwin archives may carry links; pass a `Limits.AllowLinks` flag set by the darwin stage path), so the Windows reserved-name logic is untouched.
- The launcher copy already enforces a looser version of this (`strings.HasPrefix(Clean(t), "..")` on the target only, V `install.go:234`, not relative to the link's directory: `a/b -> ../../x` passes the same check if it does not start with `..` only after Clean; note `a/b -> c/../../..` cleans to `..` and is refused, but a deep link `d1/d2/l -> ../../../x` is refused only because the cleaned target starts with `..`; a link at depth 2 targeting `../../x` is also refused, while depth-1 links to `../y` are refused too: stricter than needed, safe). Fold both into one shared helper so there is one rule (U that this is worth the refactor).

## (2) Effort and tests for the extractor change

About 1 day: extractor `case tar.TypeSymlink` with `AllowLinks`, the ancestor-link check in `admit`, a shared `safeLinkTarget(name, target)` helper, caller flag in the darwin stage path, plus docs. Tests to add in `internal/didleupdate/extract_test.go` (V existing names: `TestExtractGood:113`, `TestExtractHostileNames:137`, `TestExtractLinksAndDevices:171`, `TestExtractDuplicatesAndCaseCollision:187`, `TestExtractCaps:193`, `TestExtractGzipBombTotalCap:219`, `TestExtractWrapper:262`):
- Change `TestExtractLinksAndDevices` so absolute and `..` link targets stay refused with `AllowLinks` on and everything refused with it off.
- New `TestExtractSafeFrameworkLinks`: a `Versions/A`, `Versions/Current -> A`, `Resources -> Versions/Current/Resources` tree extracts, `os.Readlink` matches, files resolve.
- New `TestExtractWriteThroughLinkRefused`: link then `link/evil` regular file, refused, dst removed (the existing failure cleanup, `TestExtractENOSPCCleansUp:248`).
- New `TestExtractLinkLoopAndCount`: link to itself, link chains, entry cap.
- Extend `darwin_extract_test.go` (`TestDarwinExtractKeepsSignatureAndRuns:21`, macOS only) with a framework-shaped fixture and `codesign --verify --strict` after extract: needs the lab Mac (the only live proof; U until run). Also confirm the swap journal replay handles link entries (`swap_test.go`, U: it probably walks with `os.Rename` of whole items and is fine).
Security review by a second agent before merge is warranted (signed-update path).

## (3) BUILD stamp fix in `tools/macapp.sh`

Today `build = sha256(cat bundle/didle + the "bot" lines of VERSION)` (V `macapp.sh:91-97`); the launcher only refreshes an equal-version working copy when the stamp differs (V `install.go:141-146`). A UI-only change changes neither input, so the app updates nothing. Fix: hash a deterministic manifest of the whole payload instead, still computed from the UNSIGNED input bundle:
`( cd "$bundle" && find . \( -type f -o -type l \) ! -path './data/*' ! -name BUILD | LC_ALL=C sort | while read f; do if [ -L "$f" ]; then printf 'L %s %s\n' "$f" "$(readlink "$f")"; else printf 'F %s %s\n' "$f" "$(shasum -a 256 < "$f" | cut -d' ' -f1)"; fi; done; grep -i bot VERSION ) | shasum -a 256`. This covers the UI binary, frameworks and links, and keeps the VERSION bot lines. Sort with `LC_ALL=C` and avoid `ls`/mtimes so it is reproducible. Update the dry-run echo at `macapp.sh:94` and the comment at `install.go:36`. The stamp changes for every rebuild, which is wanted (a refresh keeps `data/`, V `install.go:31`). Effort about 0.25 day plus a shell test (two bundles differing only in the UI, expect different stamps; same bundle twice, same stamp). U: not run on a Mac.

## (4) Universal build question

See the layout section: the app is arm64 only today (V `macapp.sh:66-67`, Info.plist minimum macOS 15). Flutter arm64 only is consistent. Build Flutter on the Mac signing runner (no cross-compile, V bake-off-flutter:60 per macbundle doc). Do not adopt universal unless the app's minimum changes.

## (5) Slint and Gio

They produce one plain Mach-O (V macbundle doc lines 60, 65-66): no symlinks, no frameworks, so options (a) to (d) are unneeded and `bin/` plus `macsign.sh:175-177` suffice. The BUILD stamp fix (3) applies to all three toolkits, because any UI-only change is currently invisible; do it regardless of the winner (it also hashes `bin/` files the stamp ignores today). Gio additionally needs cgo on the Mac runner (V bake-off-gio:72 per macbundle doc).

## Recommendation

Fix the BUILD stamp now (cheap, toolkit-independent). Do the extractor symlink change only if Flutter is chosen, as one card with a second-agent security review and a lab-Mac `codesign --verify --strict` proof.

## Open questions

- Does `flutter build macos` need extra signing flags for hardened runtime with ad hoc signing (the dev path, V `macapp.sh:116-118`)? U.
- Can the extractor reject links only in non-darwin archives by flag, or should the manifest declare the archive kind? Coordinator decision.
