# The macOS installer: d.idle.app in a dmg (2026-12-04)

> status: current. Card `macapp`. Owner decision 2026-12-04: a real Mac installer, option A (a dmg with `d.idle.app` and the Applications link), Developer ID signed with the hardened runtime, notarized and stapled, for rc1 (0.1.5). Builds on [macos-signing-2026-12-04.md](macos-signing-2026-12-04.md). Tags: V verified on the Mac in this card (probe: [../probes/mac-app-2026-12-04.md](../probes/mac-app-2026-12-04.md)), S documented Apple behaviour, U unverified.

## Decisions

| Question | Decision | Why |
|---|---|---|
| Shape | `d.idle.app` holds a complete signed bundle folder in `Contents/Resources/bundle`; `Contents/MacOS/d.idle` is a small Go launcher (`cmd/didleapp`). | The self-updater swaps a folder next to `didle`; it must never touch a signed app in `/Applications` (that would break the seal and Gatekeeper trust). |
| Working copy | First run copies `Resources/bundle` to `~/Library/Application Support/d.idle/bundle` (mode bits and symlinks kept, no extended attributes, so no quarantine). All real work runs from there. | The updater (`internal/didleupdate`, `cmd/didlebundle`) updates exactly that folder, including its floor in `data/update/state.json`. V: the copy keeps its Developer ID signatures (`codesign --verify --strict` on `didle`, `d2d` and every dylib). |
| Data | The default data folder stays `<working copy>/data`, as in the portable bundle. A refresh moves `data/` into the new copy by rename and never copies or deletes its contents. | Keeps the updater's `dataKeep` backup and floor semantics unchanged. |
| App replacement | The user downloads a newer dmg and replaces the app. On the next start the launcher compares `Resources/bundle/VERSION` with the working copy's: newer in the app, not below the floor, and no instance running, then it refreshes the working copy (build `bundle.new`, move `data/`, rename swap, delete old). Equal: nothing. Older (the copy self-updated further): nothing. Running: it says so and leaves the copy (`d.idle stop`, start again). A damaged `state.json` refuses (the floor must not become zero). | Floor and anti-rollback stay with the updater; the app can only move the copy forward. A refresh resets the updater's kept `prev-` generation (rollback goes back one version again only after the next update). |
| Start behaviour | No arguments (a double-click): if an instance runs, `didle open` (the dashboard of that instance, from `status --json`); else `didle --background --open`; when that says "needs a game folder and a hero" (exit 64) the stub starts `didle --setup --open` detached (own session, log `app.log`): the browser page asks the first-run questions, and that process carries on as the bot. The stub exits at once; the bot is not a child of the app. With arguments (Terminal use): they go to the working copy's `didle` unchanged (`d.idle status`, `d.idle stop`, `d.idle --background --game ...`, `d.idle autostart on`). | Simplest correct: no resident process and no Dock icon to manage. |
| Dock | `LSUIElement` true: the stub has no window and lives under a second, so no Dock bounce. The dashboard is the UI. | U: Dock behaviour not observed (no GUI session was driven). |
| Autostart | The existing `didle autostart on|off|status` (LaunchAgent `app.didle.launcher.plist`) is reused. It points at the working copy's `didle`, a stable path that survives app replacement and updates. Off by default; opt-in by `d.idle autostart on`. V: from the app, with HOME redirected, the plist is valid (`plutil -lint`), points at the working copy, `off` removes it. U: login actually starts it (needs a real login). | No new code path. |
| Bundle id | `app.didle.app` (the launch agent label is `app.didle.launcher`). | Existing `app.didle.*` convention. |
| Icon | `assets/branding/final/icon-512.png` (the project's icon) resized by `sips` into an iconset, `iconutil -c icns`. No new branding. | |
| Min macOS | `LSMinimumSystemVersion` 15.0 (the fork build's `max_minos`). | |
| DMG | Plain `hdiutil create -srcfolder` (UDZO): `d.idle.app`, an `Applications` symlink, `README.txt`; volume name `d.idle <version>`. Signed, notarized, stapled. No `.DS_Store` layout. | A `.DS_Store` written through Finder and osascript needs a GUI session and is flaky in CI; `create-dmg` is not preinstalled on the runner and would need pinning. Cost: Finder opens the dmg with default icon-view placement instead of a hand-placed one. |
| Signing order | Every Mach-O in `Resources/bundle` (dylibs first, `macsign.sh --sign-only`), then `Contents/MacOS/d.idle`, then the app (hardened runtime, timestamp, no entitlements: the shipped plist has none active). Then notarize the app zip and staple the app, then the dmg: sign, notarize, staple. | Apple's inside-out rule; the app ticket lets the dragged-out app pass offline. |

## Pieces

- `cmd/didleapp` (launcher), `release/macos/Info.plist.in`, `tools/macapp.sh` (Bash 3.2; `--dry-run`, `--adhoc-test`, `--notarize`, `--dmg`, `--launcher`), `tools/macapp_test.sh` (dry-run test), `tools/macsign.sh --sign-only` (new mode: sign and verify the Mach-O files only).
- CI: job `mac-sign` (still off: `DIDLE_MAC_SIGN`, `app-release` approval, after the `mac` job, which needs `DIDLE_MAC_ENABLED` or the `mac` input) gained `setup-go` and the step "Build, sign and notarize d.idle.app and the dmg", uploading the artifact `didle-mac-app` (the dmg only). Nothing attaches it to the draft release: that is a separate, later decision. Checked by YAML parse and `bash -n` of every run block only (U on a runner).
- Build by hand on the Mac (the keychain must be unlocked: see the probe): `MACSIGN_IDENTITY=<hash or name> MACSIGN_NOTARY_PROFILE=didle-notary tools/macapp.sh --notarize --dmg --out OUT BUNDLE_DIR`, where BUNDLE_DIR is a COPY of the unpacked bundle without `data/`.

## Not covered

- Notarization and stapling (profile missing on the Mac, see the probe), Gatekeeper's verdict on a quarantined app, a launch from Finder or `open`, Dock behaviour, login autostart, a Sparkle-style app auto-update (the app is replaced by hand; the working copy updates itself).
- The first run still shows the browser first-run page; the bot's hero data lives in the working copy, so deleting `~/Library/Application Support/d.idle` removes the hero (the README says so).


## Refresh rule with a BUILD stamp (appfresh, 2026-12-05)

Bug: a new app with the same VERSION but a newer didle never refreshed the working copy. `tools/macapp.sh` now writes `Contents/Resources/bundle/BUILD` (`sha256:` of the unsigned launcher `didle`, which embeds the bot commit, plus any bot lines of VERSION). `cmd/didleapp` compares VERSION first, then BUILD:

| App VERSION vs copy | BUILD | Floor / running | Outcome |
|---|---|---|---|
| lower | any | - | Newer (left alone; the updater moved ahead) |
| equal | app has none | - | Current (nothing to compare) |
| equal | same | - | Current |
| equal | differs, or copy has none (older app) | floor above app VERSION | Newer |
| equal | differs, or copy has none | instance running | Busy (stop, start the app again) |
| equal | differs, or copy has none | idle | Refreshed |
| higher | any | floor above app VERSION | Newer |
| higher | any | running | Busy |
| higher | any | idle | Refreshed |

A refresh never touches `data/` (renamed across), builds `bundle.new`, swaps by rename, and now keeps the replaced program files as `bundle.prev` (one generation, no data inside) instead of deleting them. The menu bar helper's failure text is now "d.idle needs an update: reopen d.idle.app". A Swift or launcher change needs a new notarization run by the owner.
