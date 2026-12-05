# Release path review: build, sign, publish, update (2026-12-04)

> status: current. Card `releasepath`. Consumers: the owner's rc test of the first self-update (0.1.4 to the next release), the first-non-rc requirement "fixed update path". Nothing was published, tagged, drafted or posted; no workflow was run. Tags: V verified in this job (say how), S secondary (read in code or documented), U unverified. "fixture" means a local test feed with a THROWAWAY key; "real feed" means the public GitHub release `didle-v0.1.4` and the production key.

## 1. What the update path proves, and what it does not

Proved (V):
- The real published 0.1.4 release verifies: `release/didlesign verify` against the embedded production key prints `ok`, `sha256sum -c SHA256SUMS` passes for the Linux archive and the manifest, and `didle --update --check` of the real 0.1.4 Linux launcher, run from a temp copy whose `VERSION` was set to 0.1.3 and channel rc, queried the real GitHub API, verified the real signature and said `didle 0.1.4 is available (you have 0.1.3) [release candidate]`; on the stable channel it said `no release found` (the prerelease flag hides it).
- A full real-network update ran on Linux: the same temp copy downloaded the real 231 MB archive, checked size and sha256 against the signed manifest, staged it, applied it at the next start (journal, data backup, swap, the new real 0.1.4 launcher's `--selftest-update`, commit, restart into the new launcher) and recorded the floor in `data/update/state.json` (seq 5, version 0.1.4); `.upd/prev-0.1.3` and `data-backup-0.1.3` were kept. `--rollback` of this faked install correctly failed its self-test (the "old" launcher is the same 0.1.4 binary, so it refuses to be 0.1.3), rolled the rollback back, and `--clean-update` emptied `.upd`. Caveat: the install was a copy of 0.1.4 with `VERSION` edited, not a true 0.1.3.
- New tests with two REAL compiled launchers (old 0.1.0, new 0.2.0) and a fixture feed (`cmd/didlebundle/e2e_real_test.go`): update, restart into the new launcher, the new launcher's real self-test, floor recorded, the same release again refused as not newer, real `--rollback` with the old launcher's self-test, data untouched, `--clean-update`; and 10 refusals through the real `--update` command, each leaving install, data and `.upd` untouched: tampered archive, signature by another key, tag of another version, `-rc1` tag with a stable manifest, truncated and oversize download, installed newer, below the recorded floor, installed too old, rc release seen from a stable install. Ran on Linux (the worker box) and natively on both macOS minis (arm64, macOS 15.1.1 and 27.0.1) from cross-compiled test binaries in `~/update-test-1`, deleted afterwards. The 10 refusals plus chain pass on all three.
- The macOS pieces no fixture reached: the real extractor keeps an ad hoc code signature valid (`codesign --verify --strict` after extraction), the extracted program runs and carries no quarantine attribute although the archive had one (`TestDarwinExtractKeepsSignatureAndRuns`, ran on both minis); a running executable can be renamed on APFS and the replacement file runs while the old process continues (checked with a tiny arm64 program in `~/update-test-2`, deleted); a program with `com.apple.quarantine` set still runs from a shell.
- Reproducibility of the Go parts: `didlebundle` built for linux/amd64, windows/amd64 and darwin/arm64 from two different source paths with `-trimpath -buildvcs=false` gives byte-identical binaries (cmp). `didlepack` writes sorted names, fixed times and owners (`TestTarDeterministic`).

Not proved:
- No real update between two DIFFERENT release builds has ever run on any real machine: 0.1.4 is the first release with a working client and no later release exists. The first true self-update is the rc test in section 6.
- The production client has no test hook (key embedded, API base URL fixed, host allow-list GitHub only). I did not weaken it. Every negative case above therefore runs through the real command with seams the tests already use (a `Client` with a local base URL, `ReplaceKeys`). What stays unproved: the HTTP path through github.com redirects to `*.githubusercontent.com` for a NEW release (the 0.1.4 download did exercise it, V), a release list longer than one page, ETag use (the launcher passes none).
- Windows: nothing ran. Mac: no published darwin asset exists (the 0.1.4 release has six files), so no mac update from a real feed.
- Gatekeeper, notarization and the Developer ID path (`mac-sign`) have never run (certificate and secrets do not exist yet).

## 2. The update path per OS

Common front half (code read, V on Linux with the real feed as listed above): `didle` start, then `--update` or a startup hook.

| Step | Where | Linux x86_64 | Windows x86_64 | macOS arm64 |
|---|---|---|---|---|
| Find the release | `fetch.go` `Check`: GET `api.github.com/repos/shatteredeagle/d-idle/releases?per_page=30`; tags `didle-v*` only, drafts skipped, a `-rcN` tag or prerelease flag only on channel rc (`update_channel` in `data/didle.json`, default stable); newest by version, stable beats its own rc | V real feed | S (0.1.3 `--update --check` ran on a real Windows PC: `no release found`, drill 0.1.3) | S fixture + darwin manifest test |
| Hosts and redirects | https only, hosts `api.github.com`, `github.com`, `*.githubusercontent.com`, redirects re-checked | V real (0.1.4 download redirected) + fixture tests | S | S |
| Manifest + signature | `MANIFEST.json` (1 MiB cap) and `MANIFEST.json.sig` (4 KiB cap) as release assets; `Verify` checks the Ed25519 signature over the exact bytes BEFORE parsing; strict parse (unknown fields refused) | V real key and real manifest | same code, S | same code, S |
| Which public key, pinned where | `internal/didleupdate/pubkeys/*.pub` embedded with `go:embed`, at most 2 (current + next); today ONE file, a byte copy of the shared updater key (`container-current.pub`, owner decision 2026-12-01, pinned by `TestEmbeddedKeyIsContainerCurrent`); no key file means updates are refused (`ErrNoKeys`) | V | V (same embed) | V |
| Tag and channel rules | `matchesTag`: manifest version must equal the tag's base version; a `-rcN` tag needs an rc manifest; a plain tag carries either channel (the workflow only makes plain tags); `Admit`: floor (seq, version) first, revoked, rc manifest vs stable install, newer by `(version, seq)`, `min_updatable_from`, `data_schema` | V fixture (10 refusals) | V fixture (Linux run of same code) | V fixture on both minis |
| Asset choice and space | `PickAsset(GOOS, arch)` (`linux/x86_64`, `windows/x86_64`, `darwin/arm64`); `CheckSpace` needs 1.2 x (archive + unpacked) free; the 600 MiB hard cap per archive | V real; space S + `TestStageNoSpace` | S (Windows free-space call `space_windows.go` never run) | S |
| Download and hash | streamed to `.upd/dl/<name>.part`, signed size is a hard cap, sha256 computed while streaming, partial deleted on any mismatch, then renamed | V real 231 MB; truncated and oversize V fixture | S | S |
| Quarantine / Gatekeeper / SmartScreen | Go's HTTP client sets no mark-of-the-web or quarantine attribute, so a self-update is never assessed by the OS download checks; only a hand-downloaded first install is | n/a | S: the first install from a browser zip carries MOTW and the exe is unsigned (SmartScreen warns); an update does not | V that extraction keeps a valid ad hoc signature and drops quarantine; S that Gatekeeper does not assess it; U for a notarized bundle |
| Extract and stage | `Stage`: wrapper folder `didle-<version>/` required and stripped; refuses absolute and `..` paths, links, devices, setuid, `data/`, duplicates and case collisions, size lies, zip/gzip bombs; the launcher's `FindLayoutOS` must accept the tree; `READY.json` written last | V real archive | S (`ExtractZip` fixture only; the real zip was never staged on Windows) | V extractor on APFS |
| Swap | `Apply` at the next start (or on `y` in the interactive prompt when no other didle holds the data lock): `Recover` first, journal, data safety copy (`didle.json`, `save`, `watch.token`), rename old items into `.upd/old`, new items in, in the order `d2d`, `bin`, `licenses`, `SOURCE.txt`, `VERSION`, launcher last | V real | Windows cannot rename the running exe: the swap is DELEGATED to a helper (copy of the launcher in the temp folder run as `--swap-from`), rename retries 20 x 500 ms for scanners and Explorer; S only (fixture on Linux, never on Windows) | V rename of a running exe on APFS; swap logic V fixture on both minis |
| Self-test and commit | the OLD launcher runs the NEW one as `didle --selftest-update <ver>` (30 s limit, layout, `VERSION`, build version); failure rolls every item back and deletes `READY.json` so it is not retried | V real | S | V fixture on both minis |
| Restart | the old process starts the new launcher as a child with the original arguments and passes its exit status on | V real | the helper path ends with "start didle again": the user restarts | V fixture |
| Keep previous and roll back | one generation `.upd/prev-<from>` plus `data-backup-<from>`; `didle --rollback` swaps it back with the old launcher's self-test; the floor is never lowered; `--clean-update` deletes them | V fixture with real launchers; V real (failure branch) | S | V fixture on both minis |
| Crash safety | journal state after every rename; `Recover` finishes or undoes; fixtures kill the swap at every step (`TestCrashAtEveryStep`, disk full, permission error, corrupt journal) | V fixture (Linux, macOS) | S | V fixture |

## 3. Signing approval: what the approver saw, and the fix

Finding (V, workflow read): the `sign` job has `environment: app-release` with a required reviewer. A job that needs an environment with reviewers waits BEFORE its first step runs, so its "Review summary" step (manifest summary and checksums into the job summary) could never inform the approval; it only recorded what was signed afterwards. The only content on the run page at that moment was the `build` job's summary, which held SHA256SUMS and nothing else. Approving 0.1.4 through the API with only the artifact name visible was therefore a blind approval by construction. `mac-sign` (off) has the same shape, and it sits BEFORE `build`, so a macOS approval would come before the manifest even exists.

Fix on this branch (small, no run needed, YAML parsed and every `run:` block `bash -n` checked, the script run against fixture manifests built with the real `didlemanifest`):
- `tools/ci/release-review.sh` formats the review; the `build` job calls it in a new last step and appends to `GITHUB_STEP_SUMMARY`: tag, version, seq, channel, bot commit, fork tag/commit/run, workflow ref and sha and actor, the manifest sha256, a bundle table per OS (file, size, unpacked size, previous size, delta in bytes and percent, sha256, and a loud flag if the archive on disk differs from the manifest), SHA256SUMS, a unified diff of the canonical JSON of this manifest against the previous published `didle-v*` manifest (found with `gh release list`, downloaded with `gh release download`, its signature verified with the freshly built `didlesign` against the embedded keys; the summary says `ok`, `FAILED` or `unchecked`), and the source offer and notes. A failed lookup of the previous release never fails the build.
- The reviewer reads that on the run page (Summary of the `build` job) and then approves. Putting text into the "Review deployments" comment box is not possible: that comment is typed by the reviewer. If the owner wants it from a terminal, `gh api repos/<repo>/actions/runs/<id>/pending_deployments` lists the waiting environments, and the summary is the same page.
- The `sign` job now refuses unless the tag still points at the commit the `build` job built (`needs.build.outputs.bot_commit`). A tag can be deleted and re-pushed during the wait (the `didle release tags` ruleset exists, V `gh api`, but the check costs nothing).

Settings the owner should change (V by `gh api`, read only): the `app-release` environment has ONE required reviewer, `prevent_self_review` false (unavoidable for a sole owner) and NO deployment branch policy (`deployment_branch_policy: null`). Anyone with write access can therefore dispatch the workflow from a branch with a modified workflow file and ask for the key; the reviewer is the only gate and (before this fix) saw nothing. Set the policy to "selected branches and tags": tag `didle-v*` and `main` only, so a branch workflow can never reach the key. Also consider separate environments: `app-release` (container line, `app-release.yml`) and the didle sign job share one key store today, so a reviewer approving one cannot tell which workflow asked; a `didle-sign` environment and a `mac-notarize` environment for the Apple secrets would keep the Apple credentials out of reach of the signing-key job and vice versa.

## 4. Review findings, ranked

1. HIGH, fixed: blind approval (section 3). The approval is the last control before the key signs; 0.1.4 went through it with no review material.
2. HIGH, owner setting: `app-release` has no deployment ref policy (section 3). A write-access collaborator, a compromised token or a compromised dependency of a PR bot can run a modified workflow and ask for the key, with only a human click in between.
3. MEDIUM, by design: code at the tag runs with the key. The sign step is `go run ./release/didlesign sign -key-env ...` from the checkout; any change to `release/didlesign`, `internal/selfupdate` or the module lands in the signing process. There are no third-party Go modules (`go.mod` has no `require`, V), which removes dependency poisoning, but a malicious change merged to `main` and tagged would sign with the real key. Mitigations: required review and a CODEOWNERS entry for `release/`, `internal/selfupdate/`, `internal/didleupdate/`, `.github/`, `tools/macsign.sh`; the section 3 summary shows the bot commit; sign with a binary built in the `build` job and attested (item 6) instead of `go run` at sign time.
4. MEDIUM: one key for two update lines. The container updater and the didle updater share one Ed25519 key and one environment secret (owner decision 2026-12-01). The manifests cannot be confused (`schema` 2 and `kind` `didle-portable`, strict parse), but a key compromise or a mistaken approval affects both, and rotation (`MaxKeys` 2) needs a release signed by the old key to ship the new one. No key-expiry or manifest-expiry exists, so a stale signed manifest stays valid (a freeze or replay only stops installs that have no floor; installed clients refuse older seq).
5. MEDIUM: the fork's `d2d` is trusted by run id and commit, not by content. `fork-pins.json` pins repo, tag, commit, run id; the build refuses a run that is not at the pinned commit, not for the pinned tag, or not green. The downloaded artifact bytes are not hashed against a pin, and artifacts expire after 90 days (run 46873038160 of 2026-12-03 expires about 2027-03-03). Propose: record sha256 of each fork artifact archive in `fork-pins.json` and compare in the build step.
6. MEDIUM, proposal only: no provenance. Add `actions/attest-build-provenance` (pinned by SHA when the owner picks the version) to the build job with `permissions: id-token: write, attestations: write` on THAT job only, subjects the two or three archives; no secret is involved. Clients do not verify attestations, so this is for audit; `gh attestation verify` then proves an archive came from this workflow at this commit. Not enabled here: it needs a repository setting and a pinned action version I cannot verify offline.
7. MEDIUM: macOS sign job design (`mac-sign`, off; `docs/research/macos-signing-2026-12-04.md`). Sound parts: temporary keychain in `RUNNER_TEMP`, deleted in an `always()` step; secrets referenced only by the steps that need them; the signed archive is what `build` hashes. Findings: (a) it needs `app-release` approval separately and BEFORE the build, so two approvals in sequence and the first has no summary; (b) it shares the environment with the didle signing key, see section 3; (c) `tools/macsign.sh` and the entitlements come from the tag and run with an unlocked Developer ID key, same trust shape as item 3; (d) the notarized object is a `.zip` of the folder while the shipped asset is a `.tar.gz` repack, so the ticket cannot be stapled to the asset (documented; Gatekeeper then needs the network, and an update never triggers it); (e) the signed folder is repacked after notarization, so hashes in the manifest must come from the repack, which `build` does (the job passes `unpacked.txt`); (f) never run: certificate, secrets, hardened-runtime behaviour of `d2d` (entitlements may be needed) are U.
8. MEDIUM: `releases?per_page=30` lists every release of the repository, container line included. Release tags that are not `didle-v*` are ignored but still take page slots, so thirty newer non-didle releases would hide the newest didle release (`ErrNoRelease`). Low today, worth one `per_page=100` or a tag-filtered query later (U).
9. LOW, Windows U: the swap helper copies the launcher into the temp folder and runs it (an unsigned executable started from `%TEMP%`, a pattern some endpoint products flag); rename retries total 10 s; if an Explorer window or scanner holds a folder longer the update fails and rolls back (message tells the user to close Explorer windows).
10. LOW: bundles are reproducible only in part. Go binaries and the archive writers are byte-stable (V); the fork binaries are downloaded, the mac signature carries a timestamp, and `issued` in the manifest is `date -u`. Two builds of one tag therefore give different `MANIFEST.json` bytes but identical Go and archive bytes for the same fork artifact.
11. LOW, checked and fine (S by reading the YAML): every action in `didle-release.yml` is pinned to a full SHA (`checkout`, `setup-go`, `upload-artifact`, `download-artifact`); top-level `permissions: contents: read`, `contents: write` only in the `draft` job, `actions: read` only where the fork run is read; no `pull_request` trigger and no `id-token`; the key is referenced by exactly one step of the `sign` job; the build job uses a throwaway key and never the real one; `dry_run` defaults to true and skips `sign` and `draft`; the draft job refuses a published release and a wrong file set (6 or 7 files). Not release path but noted: `pr-review.yml` (holds `ANTHROPIC_API_KEY`), `desktop-app.yml` and `tester-image.yml` use floating `@v4/@v5/@v6` action tags; they never see the signing key, but they run in the same repository.
12. LOW: a malicious PR cannot change a signed artifact directly: the release workflows trigger on `didle-v*` tags and dispatch, not on `pull_request`, and the checkout is the tag. The path in is merging code to `main` and tagging it (item 3), or editing the workflow on a branch and dispatching it (item 2).

## 5. What a run needs (state found)

- Repository variable `DIDLE_RELEASE_ENABLED=true` exists (V `gh api`), `DIDLE_MAC_ENABLED` and `DIDLE_MAC_SIGN` do not, so the draft is six files and no macOS archive exists. The mac fork pin has run 47254441117 (artifact `d2d-macOS-arm64-macos-15`).
- Per release: `release/release.json` (`version`, `seq` +1, `channel`), `docs/releases/<version>.md`, the fork pin unchanged unless its artifacts expired.

## 6. Owner steps for the real rc test

An "rc" is not a tag form here: the workflow only accepts `didle-vX.Y.Z`, and the channel comes from `release/release.json`. The next release is `0.1.5`, seq 6, channel `rc` (published as a GitHub prerelease by the draft job).

1. Prepare (a commit on `main`): `release/release.json` `{version 0.1.5, seq 6, channel rc}`, notes in `docs/releases/0.1.5.md`. Any content change will do; the update only needs a different version and archive.
2. There is no useful dry run before the tag: the workflow reads `release/release.json`, the review script and the tag's own workflow file from the tagged commit, so a dry run needs the tag to exist (dispatch with `dry_run` true builds and shows the review summary but never reaches the signing gate). The tag push itself runs the real path and stops at the gate; rejecting the deployment there costs nothing and creates nothing.
3. Set the environment policy (section 3) BEFORE the first real run: Settings, Environments, `app-release`, "Deployment branches and tags": `didle-v*` tag and `main`.
4. Tag and push `didle-v0.1.5` (the owner; the ruleset protects it). The `build` job runs; open its Summary page and read the review block: bot commit equals the commit you tagged, fork commit equals the pin, sizes are within a few percent of 0.1.4 (Linux 231 MB, Windows 93 MB), the manifest diff shows only version, seq, issued, notes, hashes and sizes. Then approve the `sign` environment on the run page. The `draft` job creates a DRAFT prerelease with six files.
5. Inspect the draft (asset list, `MANIFEST.json`), verify offline: `go run ./release/didlesign verify -pub internal/didleupdate/pubkeys/container-current.pub -in MANIFEST.json -sig MANIFEST.json.sig` and `sha256sum -c SHA256SUMS`. Publish the draft (marked prerelease).
6. On each machine, a COPY of the 0.1.4 install (the soak folders stay untouched until the soaks end; copy with `cp -a` or `ditto`, not Finder, to keep permissions and signatures): set `"update_channel": "rc"` in `data/didle.json` (or the dashboard setting), then:
   - `./didle --update --check` expect `didle 0.1.5 is available (you have 0.1.4) [release candidate]` and `nothing was downloaded`.
   - `./didle --update`, answer `y` (or answer no and start didle: it applies at start). Expect `updated 0.1.4 -> 0.1.5`.
   - `./didle --version` says 0.1.5; `data/` unchanged (compare a listing and the save files before and after); `data/update/state.json` has seq 6.
   - `./didle --update --check` expect `up to date`.
   - `./didle --rollback` expect `rolled back 0.1.5 -> 0.1.4`, then `--version` 0.1.4 (this is the first REAL rollback), then `./didle --update` again, then `./didle --clean-update`.
   - Linux and macOS: also start the bot after the update (`didle --console` as the soak does) and confirm d2d starts.
7. macOS needs the optional archive: dispatch with `mac` = true (or set `DIDLE_MAC_ENABLED`) for the release, which adds an ad hoc signed `darwin-arm64` archive and a seventh file; without it the mac update path cannot be tested from a real feed. Do this in the same run as step 4, so all three platforms are in one manifest.
8. Failure injection (optional, Linux or mac first): disconnect the network mid-download (expect `download failed ... truncated`, nothing staged); fill a small volume (expect `not enough free disk space` before any download); kill `didle` during the swap (`kill -9` after `.upd/journal.json` appears) and start again (expect the interrupted update to be recovered).
9. Afterwards delete the rc release or leave it as the pre-release the stable channel never sees; to test the stable channel publish a later `0.1.6` with `channel` stable.

## 7. Windows test script and checklist (owner runs; nothing was run on the Windows PC)

A Windows run needs: the Windows PC on, a COPY of the 0.1.4 install (for example `C:\didle-update-test`, copy the folder with Explorer or `robocopy`), Windows Defender real-time protection ON (that is the point), the 0.1.5 rc release published (section 6), about 1 GB free, and a console (cmd.exe or PowerShell).

```
:: 1. start clean (nothing of didle running: Task Manager, no didle.exe, d2d.exe, d2bot.exe, d2dview.exe)
cd C:\didle-update-test
:: 2. rc channel: edit data\didle.json, set "update_channel": "rc" (keep the other keys)
didle.exe --version
didle.exe --update --check
::    expect: didle 0.1.5 is available (you have 0.1.4) [release candidate] ... nothing was downloaded
dir /s /b data > before.txt
:: 3. stage and apply
didle.exe --update
::    answer y. Expect either "updated 0.1.4 -> 0.1.5" or "finishing the update in a helper process; start didle again in a few seconds" (the expected Windows path: the running exe cannot be renamed)
:: 4. wait 15 seconds, then
didle.exe --version
::    expect didle 0.1.5. Check: dir "%TEMP%\didle-swap-*.exe" (the helper copy: note whether it is left behind)
dir /s /b data > after.txt
fc before.txt after.txt
::    expect only data\update\state.json and data\update differences
type data\update\state.json
::    expect seq 6, version 0.1.5
:: 5. up to date, then rollback
didle.exe --update --check
didle.exe --rollback
::    again expect the helper message, wait 15 s, didle.exe --version -> 0.1.4
:: 6. update once more and clean
didle.exe --update
didle.exe --clean-update
```

Checklist (tick each, note the exact message when it differs):
1. `--update --check` finds 0.1.5 with Defender on, no SmartScreen or Defender prompt appears for the download (Go's download carries no mark-of-the-web).
2. The Windows download (about 93 MB) completes, `.upd\dl` is removed afterwards.
3. The apply path taken: in-process or helper. Record the message. If the helper path: the helper process ends by itself, `didle.exe --version` is 0.1.5 within 15 s.
4. Defender or Explorer provoking a rename lock: repeat steps 3 to 4 once with an Explorer window open inside `C:\didle-update-test\d2d`; expect either success after retries or the message `close Explorer windows and anything else open in this folder, then run didle --update again` and an UNCHANGED 0.1.4 install (`--version` 0.1.4, `.upd` holds no journal).
5. `data\save` files identical (hash them before and after: `certutil -hashfile <file> SHA256`).
6. `didle.exe --console` starts d2d after the update (as the soak does), tray icon appears, `didle status` says running, `didle stop` stops.
7. `--rollback` returns 0.1.4 and the data is intact; the floor in `state.json` stays at seq 6.
8. No `didle`, `d2d`, `d2bot` or `d2dview` process is left after `didle stop` (Task Manager).
9. The folder path with a space and a non-ASCII letter (the 0.1.2 installer break) once: `C:\didle test ü`.

## 8. Changes on this branch

- `cmd/didlebundle/e2e_real_test.go`: real-launcher update chain and 10 refusals (env `DIDLE_E2E_OLD` and `DIDLE_E2E_NEW` accept prebuilt launchers, so the test binary can be cross-built and run on a machine without Go; without them the test builds both with the local toolchain).
- `internal/didleupdate/darwin_extract_test.go`: macOS-only extraction, signature and quarantine check.
- `tools/ci/release-review.sh` and `.github/workflows/didle-release.yml`: review summary in the build job, tag-still-built-commit check in the sign job.
- Not changed: the client, the manifest rules, the packer, the macOS job, any secret or repository setting.
