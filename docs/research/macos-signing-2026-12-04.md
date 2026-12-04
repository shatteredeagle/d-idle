# Signing and notarizing the macOS d.idle release (2026-12-04)

> status: current. Consumer: card `macsign`. Tools: `tools/macsign.sh`, `release/macos/entitlements.plist`, CI job `mac-sign` in `.github/workflows/didle-release.yml` (off). Tags: V verified in this job, S documented Apple behaviour, U unverified.

## State found (V, read-only probe on the Mac)
- The login keychain holds one codesigning identity, an "Apple Development" certificate. It cannot sign a release: Gatekeeper and notarization need a "Developer ID Application" identity, which does not exist yet. No notary credentials are known.
- `codesign`, `ditto`, `spctl`, `hdiutil`, `xcrun notarytool` (1.1.3) all run.
- `tools/macsign.sh --adhoc-test` on a COPY of the deployed 0.1.4 bundle (7 Mach-O: 3 dylibs, d2d, d2bot, d2dview, didle): every file signs and `codesign --verify --strict` passes; the `ditto` zip unpacks and still verifies with the exec bit; `tools/macsign.sh` signs inside-out (dylibs first). `codesign --verify --deep` on the bare folder fails with "bundle format unrecognized" (V), so the script verifies each Mach-O on its own. `spctl -t exec` says "rejected" for ad hoc code, as expected.
- Not run (needs the owner's certificate): a Developer ID signature, notarization, stapling, and starting d2d under the hardened runtime.

## What the owner does once
1. Create the certificate. On the Mac: Xcode > Settings > Accounts > the Apple ID > Manage Certificates > + > Developer ID Application. It lands in the login keychain with its private key. (Only the account holder role can create it; a team member gets "not permitted".)
2. Check it: `security find-identity -v -p codesigning` must list `Developer ID Application: <name> (<TEAMID>)`.
3. Store notary credentials in the keychain once, typing the secret himself: `xcrun notarytool store-credentials didle-notary` (it asks for the Apple ID, team id and an app-specific password made at appleid.apple.com, or use `--key/--key-id/--issuer` with an App Store Connect API key). The agent never sees them.
4. Sign a COPY of a bundle:
   `cp -R ~/didle-X.Y.Z /tmp/didle-X.Y.Z && MACSIGN_IDENTITY="Developer ID Application: <name> (<TEAMID>)" MACSIGN_NOTARY_PROFILE=didle-notary tools/macsign.sh --notarize --dmg --tar /tmp/didle-X.Y.Z-darwin-arm64.tar.gz /tmp/didle-X.Y.Z`
5. Verify (below) and run `/tmp/didle-X.Y.Z/didle status` and a short game start.

## What the script does (`tools/macsign.sh`)
- Refuses a missing identity, the ad hoc `-`, and any "Apple Development" identity. `--adhoc-test` exists only to test the mechanics: ad hoc, no timestamp, no runtime, refuses when `CI` or `GITHUB_ACTIONS` is set, cannot notarize.
- Finds Mach-O files with `file`, signs dylibs first, then executables: `codesign --force --options runtime --timestamp --sign "$MACSIGN_IDENTITY"`. Verifies each (`--verify --strict`), runs `spctl -a -vvv -t exec` (informational before notarization, expected "Notarized Developer ID" after).
- Packs `ditto -c -k --keepParent` into a .zip (notarytool accepts .zip, .dmg, .pkg, not .tar.gz), `notarytool submit --wait`, and on anything but "Accepted" prints `notarytool log <id>` and fails.
- `--dmg`: `hdiutil` UDZO image, signs it, notarizes it, `stapler staple` and `validate`, `spctl -t open`.
- `--tar OUT`: repacks the SIGNED folder as .tar.gz for the updater. `--dry-run` prints every command; `tools/macsign_test.sh` tests that without a Mac. shellcheck is not installed here (U); the script passes `bash -n` and runs under macOS bash 3.2 (V).

## Entitlements (`release/macos/entitlements.plist`)
None are active, on purpose (U until d2d has started once under the hardened runtime). Go programs need none. d2d loads dylibs from `d2d/lib`, all signed with the same identity, and library validation accepts "same team", so `disable-library-validation` should not be needed. The file lists, in order, what to try if the signed d2d dies at start (`disable-library-validation`, then `allow-dyld-environment-variables`, then JIT keys). The script passes the file only when it holds an active key.

## Packaging and the updater (decision)
- Stapling: a bare Mach-O or a zip of them cannot carry a ticket. Gatekeeper then asks Apple online by code directory hash (works while online; fails offline on first run of a quarantined file). A .dmg or .pkg can be stapled.
- Recommendation: keep `didle-X.Y.Z-darwin-arm64.tar.gz` as the updater asset and ALSO ship a stapled `.dmg` for first install by hand. Reason: the updater downloads with Go, so the files carry no quarantine flag and Gatekeeper does not assess them; they only need a valid signature (and run fine ad hoc today). Notarizing the zip registers the same hashes (S), so the tar.gz needs no code change. `internal/didleupdate` accepts `.tar.gz` for darwin and `.zip` is not listed for darwin; no change is made. If the macOS asset ever becomes a .zip, `platforms["darwin"]` (internal/didleupdate/manifest.go) gets `".zip"` added; `stage.go` already extracts zips.
- The manifest hashes must come from the signed tar.gz (signing changes the bytes): the CI job does this.

## CI (off): job `mac-sign` in `.github/workflows/didle-release.yml`
Runs only with the repository variable `DIDLE_MAC_SIGN=true` (not set), after the `mac` job, under the environment `app-release` (required reviewer). Secrets by name: `MACSIGN_CERT_P12_BASE64`, `MACSIGN_CERT_PASSWORD`, `MACSIGN_KEYCHAIN_PASSWORD`, `APPSTORE_API_KEY_ID`, `APPSTORE_API_ISSUER_ID`, `APPSTORE_API_KEY_P8`. It imports the certificate into a temporary keychain, stores a notary profile from the API key, runs `tools/macsign.sh --notarize --tar`, uploads `didle-mac-signed`, deletes the keychain; the `build` job takes `didle-mac-signed` when it exists, else `didle-mac`. Unverified (U): never run. To enable later: export the identity as .p12 from Keychain Access (the owner, a password he picks), base64 it into the secrets, create the API key in App Store Connect (Users and Access > Integrations), set the variable. Recommendation: sign locally on the Mac first (no secret leaves the machine), CI later.

## Verify
- `codesign -dv --verbose=4 <file>`: `Authority=Developer ID Application`, `flags=0x10000(runtime)`, a `Timestamp=` line, `TeamIdentifier=`.
- `codesign --verify --strict --verbose=2 <file>` for every Mach-O; `spctl -a -vvv -t exec <file>` says `accepted source=Notarized Developer ID`; for the dmg `spctl -a -vvv -t open --context context:primary-signature` and `xcrun stapler validate`.
- Quarantine test: download the dmg by browser (or `xattr -w com.apple.quarantine "0081;00000000;Safari;" file`) and open it; no "cannot verify" dialog.

## Failure modes
- Hardened-runtime crash at start (dyld "library not loaded", code signature invalid, JIT): see the entitlement list; read `log show` and the crash report.
- "Invalid" from notarytool: the log names the file: unsigned nested code, no secure timestamp (`--timestamp` missing or no network to Apple's timestamp server), runtime flag missing, or an SDK older than 10.9. Fix and resubmit.
- Unsigned nested code: a Mach-O the `file` scan missed (for example a script-launched helper in data/); the log lists its path.
- Re-signing after changing a file invalidates the notarized hash: always notarize the final bytes.
- First run of a quarantined, not-stapled tool offline: Gatekeeper cannot reach Apple; use the stapled dmg.
- "Apple Development" identity used: not accepted by notarization; the script refuses it.
