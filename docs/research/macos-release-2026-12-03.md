# macOS M2, build side: the `mac` release job (2026-12-03)

> status: current (card macrelease). Milestone M2 of [macos-bundle-2026-12-03.md](macos-bundle-2026-12-03.md), engine input from [macos-m1-engine-2026-12-03.md](macos-m1-engine-2026-12-03.md). Offline only: the workflow has NEVER run (U), nothing was run on a Mac or a macOS runner. Tags: V = tested offline here (test or command named), S = secondary, U = unverified.

## 1. What changed

| Piece | Change | Tag |
|---|---|---|
| `.github/workflows/didle-release.yml` | New job `mac` (runs-on `macos-15`). `build` now `needs: mac` with `if: !cancelled() && DIDLE_RELEASE_ENABLED && needs.mac.result != 'failure'`, so a skipped `mac` does not skip `build`. When `mac` ran, `build` adds the archive to `didle-out/`, the manifest (`darwin/arm64` asset) and `SHA256SUMS`, and appends the macOS source offer to `SOURCE.txt`. `draft` uploads seven files instead of six when `needs.build.outputs.mac` is true. `sign` is unchanged (it signs whatever manifest `build` made; the `app-release` approval gate is as before) | YAML parse and `bash -n` of all 18 run blocks V; expression behaviour U |
| Switch | Repository variable `DIDLE_MAC_ENABLED=true`, or on a manual run the input `mac` (default false). Both off: `mac` is skipped, `build` runs as before, the draft is the same six files | U (no run) |
| `internal/didleupdate/manifest.go` | `darwin` platform (`.tar.gz`) and arch `arm64`; only the pairs linux/x86_64, windows/x86_64 and darwin/arm64 validate | V `internal/didleupdate/darwin_test.go` |
| `cmd/didlepack` | `--os darwin`: same folder layout as Linux, dylibs in `d2d/lib` | V `TestAssembleDarwin` |
| `release/machocheck` | New stdlib checker (`debug/macho`, runs on Linux): arm64 only, minimum macOS <= `-max-minos` (15.0), every linked library under `/usr/lib/`, `/System/Library/`, `@executable_path/lib/` or `@loader_path/` (a Homebrew path or `@rpath` fails) | V fixtures in `release/machocheck/main_test.go`; also run on real `GOOS=darwin GOARCH=arm64` cross-builds of the three Go programs: passes |
| `release/fork-pins.json` | Addition only: a `mac` block (branch `didle/mac-artifact`, `commit_prefix` `85da5254ec`, `run_id` 47254441117, artifact `d2d-macOS-arm64-macos-15`, `max_minos` 15.0). The Linux and Windows values, the top-level `run_id` and the loops over `linux windows` are untouched | V diff |

## 2. Decisions

- Where Go is built: on the `macos-15` runner itself (CGO off, same ldflags as `build`). A Linux cross build also works (V: the three programs cross-build and pass `machocheck`), but the runner is needed anyway for `codesign` and the `didle --version` smoke, and one job is easier to read.
- Engine input: the fork's macOS run is a branch run (`didle/line-ci-mac`, commit `85da5254ec`), not the tag-push run the Linux and Windows pins use, so the job checks the run's `head_sha` against `mac.commit_prefix` and requires `conclusion=success`, not the tag. The full 40 digit commit comes from the run's `head_sha` (`SOURCE.txt` needs it). The fork commit is not a tagged release; a tag-push run on a mac-capable line is the cleaner pin and replaces this block when it exists. The artifact expires after 90 days like the others: re-run the fork workflow and update `run_id`. A `null` or missing `run_id` fails the job with a message (nothing is guessed).
- Bundle: `didle`, `bin/d2bot`, `bin/d2dview`, `d2d/d2d`, `d2d/lib/*.dylib` (glob, the Homebrew file names carry versions), `licenses/` (all of `release/licenses` plus a generated `MACOS-LIBRARIES.txt` naming SDL3, OpenAL Soft and StormLib; the three texts already exist there), `SOURCE.txt`, `VERSION`. arm64 only, `.tar.gz` (the updater unpacks tar.gz; the research doc preferred `.zip` for Finder, but the manifest line uses tar.gz and `.zip` for darwin can be added in one row of `platforms` later).
- Signing: ad hoc only (`codesign --force --sign -` on the Go programs, `d2d` and every dylib, then `codesign --verify --strict`). Signing happens on the inputs before `didlepack` copies them, so the archive holds the signed bytes.
- Gatekeeper: a browser-downloaded archive carries the quarantine attribute and the user must still use Open Anyway (docs/research/macos-bundle-2026-12-03.md section 6). Files fetched by our own updater are not quarantined (S).

## 3. Compatibility hazard (read before flipping the switch)

`Manifest.Validate` of every client already released rejects an unknown `os` (V in this tree: `platforms` lookup, "unknown os"). A manifest with a `darwin` asset therefore fails to parse on 0.1.x clients, and they would show an update error for the whole release, Linux and Windows users included. Clients containing this change parse it. So: ship a release with `DIDLE_MAC_ENABLED` off first (the parser change is in it), and flip the switch only once you accept that older installs must be updated by hand, or add a separate darwin manifest first (a follow-up: `MANIFEST-darwin.json` fetched only by darwin clients; not done here). This is the owner's call.

## 4. Notarization: where it would go (not done)

No certificate or secret was touched. After `Assemble, check and pack` and before the upload, a notarized line would: import a Developer ID Application certificate into a temporary keychain, `codesign --options runtime --timestamp --sign "<identity>"` each Mach-O (hardened runtime; dylibs signed first), zip the bundle for `xcrun notarytool submit --wait`, and staple (a bare tar.gz cannot be stapled; stapling needs a `.dmg` or `.app`, so the practical form is a notarized `.dmg`, task M10). Secret names it would need in the `app-release` environment: `APPLE_DEVELOPER_ID_CERT_P12` (base64), `APPLE_DEVELOPER_ID_CERT_PASSWORD`, `APPLE_TEAM_ID`, and either `APPLE_NOTARY_KEY_P8`, `APPLE_NOTARY_KEY_ID`, `APPLE_NOTARY_ISSUER_ID` (App Store Connect API key) or an app-specific password pair. The `mac` job would then need `environment: app-release`, which adds a second reviewer prompt; moving the signing step into its own job after `mac` avoids that for the unsigned dry run.

## 5. Unverified (needs a real run)

- The whole workflow on GitHub: expression syntax, `needs`/`if` semantics when `mac` is skipped, `gh run download` of the fork artifact by the default token, the artifact's real layout (the job accepts the folder at the root or one subfolder), macOS bash 3.2 and BSD `find`/`stat`/`sed`, `go run` on the runner.
- That `d2d --help` runs from the unpacked archive (it did in the fork's CI, run 47254441117, but not from our packed copy) and that `didle --version` is arm64-native.
- Everything about running on a Mac with game data (macos-m1-engine section 6).
- Where `machocheck` and the fork's own `macos_bundle.py` could disagree: the check fails closed on `@rpath` and on any file without `LC_BUILD_VERSION`.
- To try it without the variable: Actions, `didle-release`, Run workflow, `tag` an existing tag, `dry_run` true, `mac` true (the `DIDLE_RELEASE_ENABLED` variable is still required, and the tag must carry this change).
