# Stand-alone release workflow and the user's setup steps

> status: DRAFT, inert (card upd7ci). Workflow `.github/workflows/didle-release.yml` has never run on GitHub (U). Design: [standalone-selfupdate-2026-12-01.md](design/standalone-selfupdate-2026-12-01.md) sections 4 and 12. The container line is separate ([self-update-release.md](self-update-release.md)). Tags: V = checked offline here, U = needs GitHub.

## What the workflow does

Trigger: push of a tag `didle-vX.Y.Z`, or manual dispatch with `tag` and `dry_run` (default true). Every job needs the repository variable `DIDLE_RELEASE_ENABLED=true`.

1. `build` (no secrets, read-only token): checks `release/release.json` (`version` equals the tag), reads `release/fork-pins.json`, downloads the fork CI artifacts `d2d-Linux` and `d2d-Windows` of the pinned run, refuses unless that run is at the pinned commit, for the pinned tag and green. Builds `didle`, `d2bot`, `d2dview` for both systems (`-trimpath`, `CGO_ENABLED=0`, `-X main.bundleVersion=<ver> -X main.botCommit=<sha>`), assembles both bundles with `cmd/didlepack`, builds the unsigned `MANIFEST.json` with `cmd/didlemanifest`, writes `SHA256SUMS` and `SOURCE.txt`. Then verifies: `sha256sum -c`, `didlemanifest summary` (strict parse), `didle --version` of the Linux bundle, the Windows zip holds `didle.exe`, and a sign/verify round trip with a THROWAWAY key generated in the job (the real key is not used here).
2. `sign` (environment `didle-release`, required reviewer; skipped on a dry run): prints the manifest summary and checksums into the job summary, refuses when `internal/didleupdate/pubkeys/` holds no `.pub`, signs with `release/didlesign` from the secret `DIDLE_RELEASE_SIGN_KEY` (only that one step sees it), verifies against the committed `.pub` files.
3. `draft` (skipped on a dry run): `gh release create <tag> --draft` (and `--prerelease` for channel `rc`). It never publishes; a person reads the asset list and presses Publish.

`release/didlesign` exists because `cmd/d2sign sign` only accepts the container's schema-1 manifest and refuses the schema-2 one (V: it answers "neither a valid manifest nor a REVOKED document"). Same key files and signature format; tests in `release/didlesign/main_test.go`. Slice 1 or the coordinator may fold it into `d2sign` later.

## Your steps (in this order; the variable last)

1. Offline, on your own machine: `go run ./cmd/d2sign keygen -dir ~/didle-keys -name release`. The `.key` file (mode 0600) is never printed and never committed.
2. Commit only the public half: copy `release.pub` to `internal/didleupdate/pubkeys/` (it is embedded into every build; nothing can verify before this).
3. GitHub, repository settings: create the environment `didle-release`, add yourself as required reviewer, add the environment secret `DIDLE_RELEASE_SIGN_KEY` (the whole body of the `.key` file). Then delete or encrypt the loose copy of the key. GitHub creates a missing environment on first use WITHOUT reviewers, so do this before step 5.
4. Tag protection (a ruleset) for `didle-v*`: only you may create, none may update or delete.
5. Put the licence texts in `release/licenses/` (`GPL-3.0.txt` plus one file per shipped library, owner review per the licence checklist). The workflow refuses an empty folder.
6. Set the repository variable `DIDLE_RELEASE_ENABLED` to `true`.
7. Dry run first: Actions, `didle-release`, Run workflow, an existing tag, `dry_run` ticked. Read the summary and the `didle-assets` artifact.
8. A real release: bump `release/release.json` (`version`, `seq` up by one, `channel`), commit, tag `didle-vX.Y.Z`, push the tag, approve the `sign` job after reading its summary, then open the draft release and decide whether to publish.

## Fork pins

`release/fork-pins.json` names the fork tag `didle-line-20261201`, commit `ecee7dc3bfcd33a6406329e421fb92e7ba82d3a3`, and the fork CI run 46634831605 whose artifacts are used. V (2026-12-01, `git ls-remote` and `gh api`): the tag points at that commit, the run is for it, artifacts `d2d-Linux` and `d2d-Windows` exist and each holds one archive with one folder. Fork artifacts expire after 90 days: re-run the fork CI on the tag and update `run_id`. To move to a new fork line, change tag, commit and run id together in one commit.

## Not checked without GitHub (U)

- The workflow has been linted only as YAML and with `bash -n` on every run block (no actionlint offline); expression syntax, the `if:` conditions and the permissions are untested.
- Whether the default `GITHUB_TOKEN` may download another repository's artifacts with `gh run download` (public repo, `actions: read`).
- The Linux library list in `fork-pins.json` (from the artifact's `lib/` listing, not `ldd`), the pinned Windows list follows the drill.
- `didlepack` and `didlemanifest` on the real fork archives, archive sizes against `MaxAssetSize`, the Windows runner check of `didle --check`.
- Environment approval flow, tag ruleset behaviour, draft creation, `--verify-tag`.
