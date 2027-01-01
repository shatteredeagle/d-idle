# Do we need separate rc and stable release channels? (2026-12-27)

> status: analysis for the owner, docs only (card chanchk, TASK-75981). Nothing was changed, tagged, pushed or published; `gh` was used read-only. Tags: V = read in the named file:line or run command this session, U = not shown. Context: 0.1.11 ships as rc ([cut-0.1.11-checklist](cut-0.1.11-checklist.md)); promotion mechanics in [didle-promote-rc-to-stable](didle-promote-rc-to-stable.md).

> Q23 (owner 2027-01-02): DROP the rc channel; there is one stable channel. Release pages should say rc is being dropped; the plan card is with lane-ops, workflow changes are owner patch files. Until that lands, the rc text below describes today's release flow (decisions.md late-recorded 2026-12-27 line: option B, label "preview", wire value rc).
> Decision note 2027-01-01 (owner popups 2026-12-27, recorded by the audit): 0.1.11 ships on channel rc as a GitHub pre-release; option B is chosen (user-facing label "preview", wire value stays rc, publish-time check that isPrerelease equals release.json prerelease). OPEN point (audit Q23): whether separate rc and stable channels are needed at all stays an owner doubt, not decided.

## Short answer

The two channels guard three things: a stable install never sees an rc release, a stable release cannot be published past a MISSING gate, and the GitHub prerelease flag. The only real stable release so far is 0.1.7. Two of the three guards can be kept with one channel (option C); the cheap middle path is to keep the wire format and rename only what people read (option B). Recommendation at the end: B now, C only after stable has been used once more.

## 1. What each channel guards

Client (the self-update code in `internal/didleupdate` and `cmd/didlebundle`):

- V `internal/didleupdate/adapter.go:104-109`: an install is on the rc channel only when `update_channel` is exactly `rc`; empty or anything else is stable. So the default install is a stable install.
- V `cmd/didlebundle/settings.go:104-108`: the setting accepts only `""`, `stable`, `rc`; any other value is a settings error. V `cmd/didlebundle/settings.go:27`: the field is a free JSON setting (nothing else in the repo sets it; the Settings page has no channel control, `ui/lib/panels/settings.dart:5` says the `channel` field is still a TODO).
- V `internal/didleupdate/fetch.go:230`: `pick` skips a release whose tag has `-rcN` OR whose GitHub flag is prerelease unless the install is on rc. This is the first refusal: a stable install does not even download the manifest of a flagged release.
- V `internal/didleupdate/admit.go:43-45`: `Admit` refuses a manifest with `channel: rc` for a non-rc install (`ErrChannel`), "even if the flag was wrong" (also `docs/self-update-didle.md`, section "Update path rules"). This is the second refusal, and it is signed (the channel is inside the signed manifest).
- V `internal/didleupdate/fetch.go:320`: a `-rcN` tag may only carry an rc manifest. The workflow only makes plain `didle-vX.Y.Z` tags (V `docs/self-update-didle.md` "Stable and rc": the tag guard allows plain `didle-vX.Y.Z` only), so this line is dormant.
- V `internal/didleupdate/manifest.go:160`: the manifest parser rejects any channel other than `stable` or `rc`.
- V an rc install sees both: `pick` only filters when `channel != rc`; order is `(version, seq)` (`admit.go:46`, `sameVersionNewer` `admit.go:63-65`), so stable 0.1.7 does not hide a later rc 0.1.8 from rc installs and an rc install can move to the next stable.

Release process:

- V `tools/didle-release-meta.sh:28`: `channel rc` with `prerelease false` is refused; `prerelease` defaults true for rc, false for stable. The `draft` job passes `--prerelease` from it (`.github/workflows/didle-release.yml:892-903`).
- V `.github/workflows/didle-release.yml:492` and `tools/didle-gate-check.sh:66-67`: the gate table G1 to G8 stops a STABLE release on any MISSING gate; an rc only warns. This is the only mechanical gate on the channel, and it is the thing "stable" really buys. V `release/gates.json`: G2 to G5 are bound to `soaked_version` 0.1.9 and are MISSING for anything newer (checklist 0b/section 3, S).
- V the other two workflows do not read the channel: `.github/workflows/app-release.yml` and `.github/workflows/didle-mac-bundle.yml` only read `version` (`didle-mac-bundle.yml:43`); no hits for channel or prerelease in either (grep).

Observed state that matters (V `gh release list`, `gh release view didle-v0.1.10`, `gh release download ... MANIFEST.json`):

| tag | GitHub prerelease flag | signed manifest channel |
|---|---|---|
| didle-v0.1.7 | false | stable |
| didle-v0.1.8, 0.1.9 | true | rc |
| didle-v0.1.10 | **false** | **rc** |

0.1.10 is published as a normal release but its signed manifest says rc, while `release/release.json` at its tag says `prerelease: true` (V `git show didle-v0.1.10:release/release.json`); so the flag was switched off by hand at Publish (cause U; the checklist, step 9, already warns to check the flag). Effect (V by reading `pick` and `Admit`): a stable install on 0.1.7 now sees 0.1.10 as the newest release, downloads its manifest, and `Admit` refuses it with `ErrChannel`. The second guard did its job, but the first one was bypassed by a manual flag change. The rc/stable split therefore already depends on a human doing one click right; nothing in code stops it.

## 2. Does any install exist on either channel?

- U for both channels. The repo has no telemetry, usage ping or install registry (grep of `docs/self-update-didle.md` and the update-path design found none; the update check is off by default, V `docs/process/didle-promote-rc-to-stable.md` section 4, D3). The updater only does anonymous GET requests to GitHub; GitHub does not tell us which channel a client uses.
- V `gh api` summed asset download counts per release: 0.1.3 38, 0.1.4 84, 0.1.6 48, 0.1.7 20, 0.1.8 34, 0.1.9 16, 0.1.10 18 (0.1.5 is a draft, never published). These are downloads of any asset, include our own test downloads and the manifest fetches of updaters, and say nothing about channel or about people still running it. At most they show about 20 downloads of the only stable release (0.1.7) and about 18 of the latest rc.
- S: installs are friends and testers (the notes say so; `docs/releases/0.1.10.md`: "Install it only if you use the rc update channel"). Nobody can have chosen rc by accident, because only a hand-edited setting selects it (see above); anyone who did not edit it is on stable and has been offered nothing newer than 0.1.7 since 2026-12-12 (V: 0.1.8 to 0.1.10 are rc; 0.1.10 only errors, see above).

## 3. Options

### A. Keep both as they are

- Changes: none. For 0.1.11 flip nothing; keep `release.json` `channel: rc`, `prerelease: true`.
- Fix the one real hole: a process step, not code. In the cut checklist step 9 and in the draft job, assert that the published flag equals `release.json`'s `prerelease` (a `gh release view --json isPrerelease` check). That would be a small workflow or doc change in its own card.
- Risk to 0.1.10 installs: none (V, nothing changes). Update path unchanged.
- Cost: the stable channel is empty after 0.1.7, so a default install is stranded on 0.1.7 with a visible error for each newer release; testers need a hand-edited setting to get any update.

### B. Rename rc to "preview" in what people read; open stable only when G1 to G5 are green

- The key constraint (V): a 0.1.10 client only understands the wire values `stable` and `rc`. Manifest parser `manifest.go:160` rejects any other manifest channel; settings loader `settings.go:106-107` rejects any other `update_channel` (and a settings error is returned to the caller; U what the launcher does with it). So the wire value `rc` must stay in the signed manifest and in `update_channel`; a manifest saying `preview` would be rejected by every installed client and would break the update path.
- Therefore B is a label rename only. Files that would change (all outside this card):
  - docs/notes: `docs/releases/*.md` text for new releases ("release candidate" becomes "preview"), `docs/self-update-didle.md` "Stable and rc", `docs/process/didle-promote-rc-to-stable.md`, `docs/process/cut-0.1.11-checklist.md`, `release/release.json` `notes` text (keep `"channel": "rc"`).
  - UI/launcher text: `cmd/didlebundle/update.go:200-204` (`channelNote` prints " [release candidate]"), and the Settings page label once the channel control exists (`ui/lib/panels/settings.dart:5`). Optionally accept `preview` as an alias on load in `settings.go:104-108` and map it to `rc`; never write it (a newer client writing it would break an older one reading the same data folder, U whether a downgrade path exists).
  - Nothing in the workflows, `didle-release-meta.sh`, `manifest.go`, `admit.go`, `fetch.go` or the gate check.
- "Open stable only when G1 to G5 are green" is already how it works (`didle-gate-check.sh:66-67`); B only states it as the rule in the docs.
- Risk to 0.1.10 installs: none for the label (V, no wire change). The alias is additive and old clients never see it. Update path unchanged.
- Cost: low; the word change helps testers, but the stable channel stays empty until gates close.

### C. One channel, gates enforced at publish

- Idea: drop the client distinction; every install takes the newest release; the gate check becomes a hard stop for every tag, or a waiver file per tag (as G1 had for 0.1.10).
- Changes (large, touching the signed protocol):
  - Client: `fetch.go:230` (stop filtering by channel), `admit.go:43-45` (remove or ignore the channel check), `adapter.go:104-109`, `adapter_env.go:29,85`, `settings.go:27,104-108`, `update.go:200-204`, `internal/selfupdate` (the `Channel` field of the status, V `adapter.go:94`).
  - Manifest: keep the `channel` field for compatibility (old clients still require `stable` or `rc`, `manifest.go:160`, and an old stable client refuses an `rc` manifest, `admit.go:43`). To be understood by 0.1.10 installs every new manifest would have to say `stable`. So C means: from the first C release on, ALL releases are signed as `stable` and published without the prerelease flag.
  - Process: `tools/didle-release-meta.sh` (prerelease derivation, line 28 rule), `tools/didle-gate-check.sh` (66-67: always exit 1 on MISSING, or a documented waiver file), `.github/workflows/didle-release.yml:492` (comment), `release/gates.json`, `release/release.json`, tests `tools/didle-release-meta_test.sh`, `tools/didle-gate-check_test.sh`, `docs/self-update-didle.md`, release notes template. The workflow files are a protected path (the owner applies them, `lanes/ops/CLAUDE.md`).
- Risk to 0.1.10 installs (V by reading the code): a 0.1.10 stable install would accept a `stable` manifest as before, so those clients update; a 0.1.10 rc install also accepts it. But every rc or work-in-progress cut would then be offered to the default (stable) population, with only the gate table as protection, and today G2 to G5 are MISSING for the current version (S, checklist). With the gates as the only guard, a mistake, a waived gate (as for G1 in 0.1.10) or a flag slip (as for 0.1.10) reaches every install at once; the rc channel today is the only way to put a test build in front of testers without that. Also, a client that is already on a newer release can no longer be steered back (no downgrade, `ErrDowngrade`), so a bad release cannot be recalled other than by a higher seq (V `didle-promote-rc-to-stable.md` section 5).
- Cost: highest, and it removes the only refusal the client enforces on its own.

## 4. Recommendation

B now, A's one-line process fix with it, C not yet.

- Reason 1: the wire values are frozen by installed clients (V `manifest.go:160`, `settings.go:106-107`), so any rename that touches the manifest breaks the update path; only the label can change safely.
- Reason 2: the one incident that exists (0.1.10 published as a normal release with an rc manifest) is a process slip, fixed by checking the flag against `release.json` at Publish, not by removing the channel. Without the channel the same slip would be a stable release with unmet gates in front of every install.
- Reason 3: U is the install count by channel. With about 20 downloads per release and no telemetry, removing the guard buys little and the risk is not measurable. Revisit C after one real stable release (0.1.12 or later) shows how many installs follow it (a count the owner could read from the download numbers of that release).

Follow-up cards to propose (none created here): (1) Publish-time check that `isPrerelease` equals `release.json` `prerelease` (ops lane, workflow text prepared for the owner, protected path); (2) label rename "release candidate" to "preview" in notes, `channelNote` and the Settings label, wire values untouched; (3) the owner's decision whether stable installs stranded on 0.1.7 should get a note in the 0.1.11 release text (they will see an error offering rc 0.1.10 as long as the flag stays off, see section 1).

## 5. Not verified

- U: which channel any install uses; whether anyone is on stable 0.1.7.
- U: why the 0.1.10 flag is off (manual Publish change is the only reading of the evidence).
- U: how the launcher reacts to a settings error from an unknown `update_channel` value (code returns the error at `settings.go:107`; the caller was not read).
- U: whether an `ErrChannel` result is shown to a stable user as an error or as "up to date" (`adapter.go:175` and `cmd/didlebundle/update.go:137` apply `Admit`; the display path was not read).
