# d.idle update path after the feed retirement (design, 2026-12-08)

> status: point-in-time (banner added 2027-01-02, dated-name triage): a dated record, not kept up to date; today's rules are in docs/decisions.md.

> status: design, decision-ready (card updatepath, TASK-16742). Docs only; nothing here is built. Builds on [standalone-selfupdate-2026-12-01.md](standalone-selfupdate-2026-12-01.md) (the original design: manifest, signing, swap), [../standalone-update.md](../standalone-update.md), [../self-update-didle.md](../self-update-didle.md), [../research/macos-release-2026-12-03.md](../research/macos-release-2026-12-03.md) section 3 and [../archive/friend-feed.md](../archive/friend-feed.md) (the retired feed).
> Tags: V = read in code or a doc (cited) or run read-only on 2026-12-08 (command named); S = inferred, or GitHub/Apple/Microsoft behaviour from memory not re-checked here.

## 0. Answer in five lines

1. The stand-alone client never used the retired feed. It has always asked GitHub directly (`api.github.com/repos/shatteredeagle/d-idle/releases`, V `internal/didleupdate/fetch.go` `Check`, `DefaultRepo`); the retired self-hosted feed (`D2BOT_UPDATE_FEED`) was a container-only override (V `internal/selfupdate/feed.go`, `cmd/d2bot/update.go`). So no new server is needed: GitHub Releases of the public repo stays the source, and the code is already built.
2. What actually stops 0.1.4 from updating is three release-side facts, not the feed: every release so far is a GitHub prerelease with `channel: rc`, while installs default to the stable channel and therefore see nothing; the 0.1.5 build puts a `darwin` asset into `MANIFEST.json`, which the 0.1.4 parser rejects; and nobody has ever run a real update between two published releases (section 1).
3. Fix on the release side: from the next release, publish as a normal (stable) release, keep `MANIFEST.json` parseable by 0.1.4 (Linux and Windows assets only, no new fields), and put the macOS asset in a second signed file `MANIFEST-darwin.json`. Then a 0.1.4 Linux or Windows install updates with one `didle --update`; Mac installs and 0.1.0 to 0.1.3 need one manual install.
4. Trust stays as built: an Ed25519 signature over the manifest from the existing updater key (CI `sign` job behind the `app-release` reviewer), the public key embedded in every binary, seq/version floor against downgrade. Add a second, d.idle-only key now so rotation never needs a manual reinstall.
5. `update_check` stays off by default (privacy, the stranger target); the dashboard always shows the version and a "Check now" button, and the Settings/Setup page shows the opt-in in plain words. No live question (ADR 0034).

## 1. What is true today (V unless tagged)

| Fact | Source |
|---|---|
| The stand-alone client lists releases with one unauthenticated API call, `GET https://api.github.com/repos/shatteredeagle/d-idle/releases?per_page=30`, then fetches `MANIFEST.json` and `MANIFEST.json.sig` via `browser_download_url`, verifies the signature BEFORE parsing, binds the manifest version to the tag, and only on a click downloads the archive with a size cap and a streaming SHA-256 | `internal/didleupdate/fetch.go` (`Check`, `small`, `Download`), `keys.go` (`Verify`) |
| No token, no identifier: only `User-Agent: didle-updater/<version>`; host allow-list `api.github.com`, `github.com`, `*.githubusercontent.com`, also on redirects; https only | `fetch.go` `DefaultAllow`, `httpc` |
| The asset redirect goes to `release-assets.githubusercontent.com` (inside the allow-list) | V `curl -I` of the 0.1.4 `MANIFEST.json` download URL, 2026-12-08 |
| Unauthenticated limit is 60 requests per hour per IP; the list response carries an `ETag` | V response headers, 2026-12-08 |
| `GET /releases/latest` and `github.com/.../releases/latest/download/MANIFEST.json` both answer 404 today, because every published release (0.1.3, 0.1.4) is a prerelease | V `gh api .../releases/latest`, `curl -I`, 2026-12-08 |
| `pick` skips prereleases and `-rcN` tags unless `update_channel` is `rc`; `Admit` refuses a `channel: rc` manifest for a stable install. `update_channel` is empty (stable) unless the user set it | `fetch.go` `pick`, `admit.go`, `cmd/didlebundle/settings.go` |
| `release/release.json` for 0.1.4 and 0.1.5 says `channel: rc`; the workflow adds `--prerelease` for rc | `git show didle-v0.1.4:release/release.json`, `.github/workflows/didle-release.yml` line 667 |
| The 0.1.4 parser knows only `linux` and `windows`; 0.1.5 added `darwin`. `Asset.validate` fails on an unknown os, so the whole manifest fails, and `Parse` refuses unknown fields | `git show didle-v0.1.4:internal/didleupdate/manifest.go`; `manifest.go` `Parse`, `validate` |
| 0.1.4's published `MANIFEST.json` has Linux and Windows assets only; the 0.1.4 dmg was attached by hand and is not a manifest asset | V `gh api .../releases`, `gh release download didle-v0.1.4 -p MANIFEST.json`, 2026-12-08 |
| 0.1.5 is tagged (`didle-v0.1.5`, seq 6, rc) but not on the release list yet | V `git tag`, `gh api .../releases`, 2026-12-08 |
| 0.1.2 and 0.1.3 cannot self-update at all (VERSION reader, tag match, wrapper folder) | `docs/self-update-didle.md` "Update path rules" |
| 0.1.4 contains the update fixes (`updfix`, commit `3b078b723`) but not the Windows swap report (`winswapfix`, `a0fb64526`) | V `git merge-base --is-ancestor`, 2026-12-08 |
| One key is embedded (`pubkeys/container-current.pub`, the container updater's key); two slots exist (`MaxKeys = 2`) | `keys.go`, `docs/self-update-didle.md` "Your steps" |
| The launcher passes no ETag to `Check` (`u.client().Check(ctx, "", ...)`), so each check is a full list response | `cmd/didlebundle/update.go` `check` |
| No environment variable can point the shipped client at another repository or host (only `DIDLE_UPDATE=off`) | `adapter_env.go`, `update.go` |
| The Mac app (`cmd/didleapp`) copies its embedded bundle to `~/Library/Application Support/d.idle/bundle` and the self-updater swaps THAT copy, never the signed `.app`; a newer working copy is left alone; a refresh from a newer app moves `data/` across by rename and keeps the old program files as `bundle.prev` (no data inside) | `cmd/didleapp/install.go` `Ensure`, `replace` |
| The swap's data backup copies only `didle.json`, `save/` and `watch.token`, and always from `<bundle>/data`, also when `--data` or `DIDLE_DATA` moved the data folder | `internal/didleupdate/swap.go` `dataKeep`, `backupData` |

Consequence: the 0.1.5 notes' sentence "0.1.4 can no longer update itself to this release because no update feed is running" names the wrong cause. A 0.1.4 install on the default channel would simply find nothing; one on the rc channel would get a parse error from the darwin asset. Neither is about the feed. The notes need a one-line correction (card `upd6-docs`).

## 2. Question 1: where clients find the latest release

Options:

| Option | For | Against |
|---|---|---|
| A. Keep the Releases list API (built) | Already built and tested (`TestUpdateClientAcceptsWorkflowOutput`, V `docs/self-update-didle.md`); serves both channels; the tag is known for `matchesTag`; one API call per check | 60 per hour per IP, shared with everything else on that IP (S: a once-per-start check never comes close) |
| B. `releases/latest` API | One small response | Cannot see prereleases, so no rc channel; still the API limit |
| C. Fixed URL `github.com/<repo>/releases/latest/download/MANIFEST.json` | Not under the API limit (S); no JSON list to parse | Stable only; the tag must be read from the redirect to keep the tag binding; the redirect target is a signed short-lived URL (V) |
| D. A server of our own (the retired path) | Full control | The owner retired it; a home host behind a tunnel is the wrong thing for strangers; adds a host to trust for availability |

Recommendation: A, unchanged as primary, plus two small client changes: store the `ETag` in `data/update/state.json` and send `If-None-Match` (a 304 answers in a few bytes; S: GitHub does not count a 304 against the limit), and on a rate-limit answer for the stable channel fall back once to C (optional, card `upd2-client`). Offline behaviour stays as built: a failed check prints the reason, changes no state and never retries in a loop (V `fetch.go`, design 2026-12-01 section 9).

Channels: the real blocker. Recommend (owner decision D1): from the next release, publish normal releases with `channel: stable` and no prerelease flag, and call the beta a beta in the notes, not in the channel. Keep `rc` plus `--prerelease` only for drills and candidates that friends should not get. Then `releases/latest` stops answering 404, option C becomes usable, and every install on the default setting can see the release.

No tokens in the client, ever (V today; a token in a shipped binary is public).

## 3. Question 2: trust

As built (V `keys.go`, `fetch.go`, `admit.go`, `docs/self-update-didle.md`):
- The signature is checked before any field is believed; the key list is embedded at build time; at most two keys.
- The manifest is bound to its tag (`matchesTag`), so an old signed manifest cannot be re-attached to a newer tag.
- Downgrade: `Admit` refuses a seq or version below the floor in `data/update/state.json` and a version not newer than the installed one; `revoke` bans listed versions; `min_updatable_from` refuses too-old installs; `data_schema` refuses a release that cannot read the data on disk.
- Hashes and sizes of the archive come from the signed manifest only.

If GitHub or the release is compromised:
- Someone who can upload assets but cannot sign: every client refuses the manifest ("not signed by the d.idle release key"); nothing is downloaded (V). They can delete or hide releases (a freeze: clients see nothing new). Freeze is not detectable and is accepted (S).
- Someone who controls the GitHub account: the private key is a GitHub Environment secret (`D2SIGN_PRIVATE_KEY` in `app-release`, V `docs/self-update-didle.md`), so an account takeover can in principle edit the environment protection and run a job that signs. In practice the GitHub account is the trust root (S). Mitigations: two-factor login, the required reviewer, the `didle-v*` tag ruleset. The stronger alternative is offline signing on the owner's machine (`release/didlesign sign -key FILE`), which costs a manual step per release. Recommendation: keep CI signing for now; revisit if the user base grows (part of D4).
- One key for two lines: the container line and d.idle share the key (decision 2026-12-01). A leak hits both. The container line is now the second packaging (ADR 0032, V `docs/decisions.md`).

Key rotation (owner decision D4): the second slot is empty, so today a lost or leaked key would strand every install on a manual reinstall. Recommend: the owner generates a d.idle-only key pair offline now (`d2sign keygen`), commits only the public half as `internal/didleupdate/pubkeys/didle-next.pub`, and the next release embeds both keys. Later a release signed by the old key switches the CI secret to the new key and the release after that drops the old `.pub`. No agent ever sees a private key.

## 4. Question 3: platforms

Linux (V built, S the platform rule): staged in `.upd/`, applied at the next start, the running `didle` is renamed away (allowed on Linux), a self-test of the new launcher, automatic rollback (V `swap.go`, `docs/standalone-update.md`). Gap: the self-test does not start d2d, so a glibc floor change would pass the self-test and fail at play (S); the release ABI gate (V workflow step "Check the Linux ABI") is what catches it; keep it.

Windows (U, never drilled live): a running `.exe` is handled by the helper copy (`--swap-from`, V `docs/standalone-update.md` "Windows drill"); 0.1.4 lacks the swap report (`winswapfix`). SmartScreen and Mark-of-the-Web: files our Go updater writes carry no Zone.Identifier, so the new `didle.exe` is not a "downloaded file" to SmartScreen (S); an antivirus may still hold or scan files during the renames (retry with backoff, V `swap.go` `RenameRetries`). No Authenticode (V decision 2026-12-01). The Windows leg must be in the drill (section 9).

macOS (S on Apple behaviour; V on our layout):
- Two layers. The app shell (`/Applications/d.idle.app`: `didleapp`, the menu bar helper, `Resources/bundle`) is notarized and stapled and only ever changes by a new dmg. The working copy in `~/Library/Application Support/d.idle/bundle` is what self-updates, from the `darwin/arm64` tar.gz (V `cmd/didleapp/install.go`).
- Gatekeeper: files fetched by our updater over `net/http` carry no `com.apple.quarantine`, so no Gatekeeper prompt (S, `docs/research/macos-bundle-2026-12-03.md` section 6). The tar.gz contents are Developer ID signed with hardened runtime and notarized (V 0.1.5 notes; bare files cannot be stapled). Library validation needs every dylib signed by the same team, which `tools/macsign.sh` does (S).
- A dmg installed later with an older bundle than the self-updated working copy leaves the copy alone (`Newer`, V); a newer dmg refreshes it and keeps `data/` (V). So both paths coexist.
- The shell changes rarely (launcher, menu bar helper, tray model contract). When a release needs a newer shell, the notes say "download the new dmg"; a machine-readable "shell too old" field would be a manifest field and is deferred to the next schema (section 5).

## 5. Question 4: the clients that already exist

| Installed | Can it self-update to the next release? | One-time step |
|---|---|---|
| 0.1.0 to 0.1.3 (any OS) | No (V `docs/self-update-didle.md`) | Manual install (below) |
| 0.1.4 Linux, Windows | YES, if the next release is stable (D1) and its `MANIFEST.json` holds only Linux and Windows assets and no new field (D2). S by reading code; must be drilled | Run `didle --update` once (update_check is off, so they must be told) |
| 0.1.4 Mac (hand-attached dmg) | No: its parser rejects any darwin asset and has no darwin entry to pick | New dmg |
| 0.1.5 Linux, Windows (not yet published) | Yes, same rule | none |
| 0.1.5 Mac | Not from a `MANIFEST.json` without darwin: it never reads `MANIFEST-darwin.json` | New dmg once; self-update from 0.1.6 on |

Compatibility rule (D2): `MANIFEST.json` is frozen to what the oldest supported client parses (today 0.1.4: schema 2, Linux and Windows assets, the 0.1.4 field set). The macOS asset goes into `MANIFEST-darwin.json` plus `MANIFEST-darwin.json.sig`: same schema and key, `darwin/arm64` only, which 0.1.5 and later parse. New clients (0.1.6 and later) on darwin read `MANIFEST-darwin.json` first. A future field goes into a new file name (`MANIFEST.v3.json`) that new clients prefer, never into `MANIFEST.json`. A build-time check runs a frozen copy of the 0.1.4 rules over every `MANIFEST.json` so the workflow cannot break old clients by accident (card `upd1-compat`).

New clients also become tolerant of the future: an asset whose os or arch they do not know is skipped, not fatal (still strict on unknown fields). That makes the next platform (Linux arm64, Windows arm64) a one-row change.

What 0.1.5 should do now: ship as tagged (manual install, notes as they are plus the one-line cause fix), because its tag is fixed and nobody on 0.1.4 can reach it on the default channel anyway. The first release over the new path is 0.1.6 (S: the owner may instead re-cut 0.1.5; it changes nothing above).

Manual install, for the notes and the README (V wording from `docs/self-update-didle.md`): stop d.idle (`didle stop`); download your system's archive from the release page and check it against `SHA256SUMS`; unpack it to a new folder; move the old folder's `data/` into it (your hero, settings and token live there); start the new `didle`. Mac: open the dmg and drag d.idle to Applications, replacing the old one; the hero stays in `~/Library/Application Support/d.idle/bundle/data`.

How to tell users: the release notes' "Before you install" block, the README's install section, and a direct message from the owner to the known testers. There is no in-app channel to a 0.1.x install that does not check (by design).

## 6. Question 5: update_check default and the UI

Facts: off by default, absent means off; when on, one list request per start to `api.github.com`, nothing downloaded; `DIDLE_UPDATE=off` disables all calls (V `docs/standalone-update.md`). The dashboard banner exists (V `internal/watch/update.go`, `web/update.js`).

Options: off (today), on, or on at most once a day.

Recommendation (D3): stay OFF by default. Reasons: a stranger who downloads a game helper should not have it contact a third party without being told (privacy); the request reveals the IP and the version to GitHub (S); and the owner rule "friction-free is earned" fits a convenience the player turns on. Make it easy to find instead:
- The dashboard footer always shows "d.idle 0.1.6" and a "Check now" button (a click is consent; downloads still need a second click).
- Setup page and Settings: one row "Check for updates when d.idle starts (one request to github.com, nothing is downloaded)", off.
- When a check finds a release: one plain-words line in the banner and the existing `update-ready` notification after a download; never a modal or a question to answer before play continues (ADR 0034).
- When on: at most one automatic check per day (stored time), not per start.

## 7. Question 6: data and the hero save

V: the swap never touches `data/`; `data_schema` refuses a release older than the data; stores refuse future versions; `--rollback` and `--restore-data` exist; saves are in `<data>/save` because `D2D_USER_DIR=<data>` (V `docs/standalone-bundle.md`, card savedirs); the Mac refresh moves `data/` by rename and keeps `bundle.prev` without data (V `install.go`).

Gaps and the fix (card `upd4-data`):
1. Backup follows the real data folder (`DIDLE_DATA`, `--data`), not `<bundle>/data` (V gap above).
2. Backup the whole data folder except `logs/`, `patch/` and caches, not three names: vault, ledger and plan stores live there too (S: their exact paths were not listed here).
3. Migrations: a numbered list of data steps run by the NEW launcher after its self-test, before the bot starts, each writing the new `data_schema` last; a failed step restores the backup and starts the old version. With `data_schema` still 1, the list is empty, but the hook exists before it is needed.
4. A check that the hero files hash the same before and after every update test (design 2026-12-01 section 11; extend to the whole backed-up set).
5. Mac: the working copy's `data/` is the only hero copy; the app refresh and the self-update both keep it in place (V). The `bundle.prev` folder is program files only and may be deleted by the user safely; the notes say so.

## 8. Cards (no overlapping owns)

| Card | What | Owns | Agent-hours | Depends |
|---|---|---|---|---|
| `upd1-compat` | Skip unknown os/arch assets; on darwin read `MANIFEST-darwin.json`(+sig) first, else `MANIFEST.json`; a frozen 0.1.4 rule set `ParseLegacy014` for the build check; tests with throwaway keys | `internal/didleupdate/manifest*.go`, `fetch*.go`, `legacy014*.go`, `darwin*_test.go` | 4 | none |
| `upd2-client` | ETag stored and sent; once-a-day startup check; optional stable fallback to `releases/latest/download`; `DIDLE_UPDATE_BASE` for drills (https, exact host, adds no key, ignored without `DIDLE_DEV=1`, like the retired feed rule) | `internal/didleupdate/adapter*.go`, `cmd/didlebundle/update.go`, `cmd/didlebundle/update_test.go` | 4 | 1 |
| `upd3-release` | Workflow writes `MANIFEST.json` (Linux, Windows) and `MANIFEST-darwin.json`, signs and uploads both (eight or nine files), runs `ParseLegacy014` on `MANIFEST.json`; `--prerelease` only for rc; `release.json` channel per D1 | `.github/workflows/didle-release.yml`, `tools/didle-release-files.sh`, `cmd/didlemanifest/`, `release/didlesign/`, `release/release.json` | 4 | 1 |
| `upd4-data` | Data backup follows the data folder, whole folder minus logs/patch, migration hook, data hash tests | `internal/didleupdate/swap*.go`, `journal*.go` | 4 | none (2 wires the data path) |
| `upd5-ui` | Footer version and Check now, Settings and Setup row, banner copy | `internal/watch/update.go`, `internal/watch/web/update.js`, `internal/watch/update_test.go`, the Setup page file named by the coordinator | 3 | 2 |
| `upd6-docs` | 0.1.5 notes cause fix, README and friend guide one-time steps, `standalone-update.md`, `self-update-didle.md` | `docs/releases/0.1.5.md`, `docs/releases/next-draft.md`, `docs/standalone-update.md`, `docs/self-update-didle.md`, `docs/friend-guide.md`, `README.md` | 2 | D1, D2 |
| `upd7-key` | Commit the owner's `didle-next.pub`, pin test | `internal/didleupdate/pubkeys/`, `internal/didleupdate/keys_test.go` | 0.5 | owner keygen |
| `upd8-drill` | Offline cross-version test (section 9) and the live drill record | `cmd/didlepack/update_e2e_test.go` (new), `docs/probes/update-drill-2026-12.md` | 3 + owner | 1 to 4 |

Total about 24.5 agent-hours. `upd1` and `upd4` can start at once; `upd2`, `upd3` follow `upd1`.

## 9. Question 7: test plan

Offline (no network, no owner):
- `httptest` fake GitHub: a release list, both manifests and signatures signed with a throwaway in-test key, archives built by the real `didlepack` (extends V `TestUpdateClientAcceptsWorkflowOutput`). Cases: stable vs rc visibility, darwin client reads the darwin manifest, Linux client never fetches it, 304 with a stored ETag, rate-limit answer and the stable fallback, tampered manifest, wrong key, tag mismatch, seq below floor, unknown os asset skipped.
- `ParseLegacy014` over the workflow's `MANIFEST.json`: fails if darwin or a new field appears.
- Swap and data: replay at every step (exists, V), plus data-tree hashes equal before and after update, rollback and failed update, with `DIDLE_DATA` outside the bundle.
- `GOOS=windows go vet` and `GOOS=darwin go vet` of the touched packages.

Drill on a throwaway release (needs the owner):
1. With `DIDLE_UPDATE_BASE` (card `upd2`): a throwaway tag on a test repository, signed by a CI run (owner approves `sign`); a lab Linux, Windows and Mac install of the new client updates, rolls back, and refuses a tampered copy. Nothing is visible to users.
2. The real path from an unmodified 0.1.4 (no override exists in 0.1.4): only when the first stable release is published. A lab 0.1.4 Linux and Windows install runs `didle --update` within minutes of Publish; if either fails, the owner edits the release back to prerelease (clients then see nothing) and the notes say "install by hand".
3. Owner steps: approve the `sign` job twice, press Publish, run or watch the Windows leg on a real PC (U today), message the testers.

## 10. Decisions the owner must make

- D1 Channel: publish the next releases as stable (not prerelease, `channel: stable`) so default installs see them; rc only for drills. Recommended: yes.
- D2 Compatibility: freeze `MANIFEST.json` for 0.1.4 (Linux and Windows only, no new fields) and ship macOS in `MANIFEST-darwin.json`; Mac 0.1.4 and 0.1.5 installs take one manual dmg. Recommended: yes; ship 0.1.5 as tagged and make 0.1.6 the first release over this path.
- D3 `update_check`: stay off by default with a visible "Check now" and a Setup/Settings row, at most one automatic check a day when on. Recommended: yes (alternative: on by default).
- D4 Keys: generate a d.idle-only next key offline now and embed its public half in the next release; keep CI signing behind the reviewer (alternative: offline signing). Recommended: yes, and yes.
- D5 Drills: allow a `DIDLE_UPDATE_BASE` drill override (dev flag only, adds no trust) so drills never publish a visible release; one real 0.1.4 check at the first stable publish. Recommended: yes.
