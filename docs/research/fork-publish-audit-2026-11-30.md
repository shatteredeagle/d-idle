# Fork publication audit: the rebase-20261130 line (2026-11-30)

> status: current (read-only audit, brief of 2026-11-30, no card). Nothing was pushed, created or changed on any remote or in the fork. Supersedes the scan inputs of [fork-publication-scan.md](fork-publication-scan.md) for the current line; its 2026-11-07 findings (F1 to F11) still hold for the three branches already public.

Tags: V = verified (how), S = secondary, U = unverified. No secret value, host, address, path or private name is quoted; classes and commit ids only. "The fork" = the private d2d fork checkout on the dev box; "forge" = its private remote.

## 0. Answer first

* Ready to publish as-is: **yes for the content** (zero credentials, hosts, IPs, home paths, personal names or Blizzard files in 160 commits, V). **Not as a plain push to the existing public branch**: the public `didle/main` is on the old lineage (merge-base 52362d52c, 4401 commits behind this line, V) and is not an ancestor of the new tip, so updating it is a force-push. The line goes out on a NEW branch name. No history surgery is required.
* Two decisions and three small follow-up commits remain (section 4): the 30 `Claude-Session` URLs (accept or strip), the stale `README-DIDLE.md` branch list, wording ("private fork", "NEVER upstream") in 6 files and `docs/control_channel.md`, and the first three-OS CI run (never run on the fork, U).
* A public repo already exists: `shatteredeagle/d2d-didle` (standalone, not a GitHub fork; the remote is called `didlegh`), published 2026-11-07 under ADR 0003's amendment (V `git remote -v`, `git ls-remote didlegh`: HEAD `0c4f302eb`, heads `didle/main`, `didle/lab2-freezeresume`, `didle/lab3-labverbs`, `fid/hitrec-modes-r2`, tags `didle-gate2-lab2`, `didle-gate2-lab3`, `didle-overlay-1`). A second remote `ghfork` (`shatteredeagle/d2decomped`) is the real GitHub fork of upstream used for PRs. The brief's "public GitHub fork" is therefore either of these; this audit recommends `d2d-didle` (section 5 and the commands in section 6).

## 1. The shipped lab line and the branches to publish

| Item | Value | How |
|---|---|---|
| Shipped lab line | `didle/rebase-20261130`, tip `d7e6d7769aeffc95b19458974d806ed6bf8f3f60` (2026-11-29) | V: local and forge heads equal (`git rev-parse`); BACKLOG TASK-1242 (forkrebase3) names it; TASK-1245 (imgroll4) says all six sandboxes run d2d `6a0e3d85` built from it |
| Content | upstream main `10cc53438` merged into the integration line; 160 commits over upstream main (148 by the agent identity, 12 by the owner's public handle, all with the vendor noreply address), 12 of them merges | V `git rev-list --count upstream/main..tip`, `git log --format=%an\|%ae\|%cn\|%ce` |
| Diff vs upstream main | 391 files, +11014 / -16534 (the minus is upstream commits after the merge base that the tip does not need to touch, see section 4 note); 57 added files: 30 `.py`, 14 `.cpp`, 12 `.hpp`, 1 `.md` (`README-DIDLE.md`) | V `git diff --stat`, `--name-status` |
| Older lines | `didle/integrate-20261129` (`1475e4828`) and every earlier `didle/rebase-*`, `devp*`, `lab*` are ancestors or siblings of the tip | V `merge-base --is-ancestor` for integrate |
| Newer than the tip (not shipped) | `fix/*`, `final/*`, `send/*`, `prep/*`, `fid/*`, `local/*`, `claim/*`, `stage/*` | upstream-PR drafts on a newer upstream base; `fix/F14-msvc`, `fix/itemgen-seed`, `final/itemgen-nr` are NOT in the tip (60 to 65 commits ahead, V). The local fork checkout is a detached HEAD at `bf7671a78` (2026-11-02) and is not the line |

Branches that would be published (one new, three kept):

1. **NEW `didle/line-20261130`** = tip `d7e6d7769` (the line; becomes the new default branch after the user's go). This is the only new history.
2. Already public and unchanged: `didle/main` (old lineage, `0c4f302eb`), `didle/lab2-freezeresume`, `didle/lab3-labverbs`, tags `didle-gate2-*`, `didle-overlay-1` (Gate 1/2 provenance; scanned 2026-11-07).
3. Tag on the new branch at publish: `didle-line-20261130` (annotated), so a bundle's `SOURCE.txt` can cite a commit that is on the remote.
4. Do NOT publish: the ~300 other forge branches (upstream-PR drafts, spikes `didle/vault-*`, `stage/*`, `wip`). The 2026-11-07 scan found a personal mailbox address as author on three commits on `stage/*` and `lab2..lab5` (F1) and game-derived vectors on `local/monsterpace*` (F8); none of them is reachable from the tip (V section 2, authors list below).

## 2. History scan (V)

Method: every added line of every commit in `upstream/main..tip` including merge commits against each parent (`git log -p -m -U0`, 781 k lines, so every blob version and every commit message and trailer), plus the tip tree, the author and committer fields, and the added-object list (`git rev-list --objects upstream/main..tip`). The regex classes are those of `cmd/leakcheck/scan.go` (domain, machine names, person names, RFC1918 IPs, home paths, lab paths, email, bearer/key/UUID) plus AWS key, GitHub token shapes, private-key blocks, Discord token shape, quoted `password|secret|token|api_key` assignments, CD-key 4x4 shapes. gitleaks and trufflehog are not installed (U for their rule sets); a clean regex sweep is not proof.

| Class | Hits in added lines | Hits in messages and metadata | Verdict |
|---|---|---|---|
| Credentials, tokens, keys, cookies, CD keys | 0 real. Matches were test-mutation names containing "skip"/"password"-like words and one decompile note naming the game's "Password:" UI string | 0 | clean |
| Lab domain, machine names, forge host, person names | 0 | 0 | clean |
| RFC1918 addresses, lab paths (`~/d2d-lab` and kin) | 0 | 0 | clean |
| Home paths | 25 lines naming the upstream maintainer's own absolute home-directory run hint in `tools/emu/*.py` docstrings and one home-path test string | 0 | not ours: the same strings exist in upstream main (V `git grep` on `upstream/main`: 13 files); ignore |
| Emails | a vendor author address in an upstream vcpkg patch header; a dummy address in a test | the vendor noreply address only (56 trailer lines) | clean (public vendor address; the 2026-11-07 F1 personal-mailbox commits are not in this line) |
| Authors and committers | 2 identities: the agent identity and the owner's public GitHub handle, both with the vendor noreply address (V `git log --format`) | | clean |
| `Claude-Session:` trailers (link to a private claude.ai session) | | 30 commits | low-medium: not a credential, but a link into a private session (decision A, section 4) |
| `Co-Authored-By: Claude ... <noreply>` / `Agent:` trailers | | 51 / 39 | info, accept |
| Upstream-owned oddities | a maintainer home path in `docs/control_channel.md` line 197 and the Sentry public DSN note | | in upstream main already (V), not ours |

Wording that becomes false or unwanted when public (S, read, not exhaustive): "Private fork addition: NEVER upstream without the user's go" and "private lab fork" in `docs/control_channel.md` (lines 231 to 243), `apps/d2d/devctl/direct_equip.hpp`, `components/game/character/gear_stats.hpp`, `hero_stats.hpp`, and the tests `creditgold_d2d.py`, `devp26_d2d.py`, `devp28_d2d.py`, `labverbs_d2d.py`, `paygold_d2d.py`, `stepverbs_d2d.py`. Reword in one follow-up commit on the new branch; history is not touched. Mentions of the bot's ADR numbers ("ADR 0022 of the bot repo", V in `debug.hpp`) are harmless.

### Lab-only verbs and the cheat gate (V by reading the tip source)

* `--lab-verbs` defaults to false: `bool opt_lab_verbs = false` (`apps/d2d/main.cpp` around line 2219) and the atomic `g_lab_verbs{false}` (`apps/d2d/devctl/debug.cpp:36`). Every `debug` sub-verb outside the read-only list is refused with `err lab verbs off: debug <verb> needs d2d --lab-verbs` (`debug.cpp:79`).
* Separate default-off flags, none implied by `--lab-verbs` unless stated: `--item-verbs` (implied by `--lab-verbs`; merc item verbs and `labels`), `--read-combat` (implied by `--lab-verbs`; combat read verbs and the journal), `--vault-verbs` (SPIKE, NOT implied), `--vault-pay` (SPIKE; `debug paygold`, `creditgold`, never implied by `--lab-verbs`), `--overlay-dir` (default empty). All set in `main.cpp` lines 2310 to 2322.
* Always on without a flag, by design (ADR of 2026-11-20, differential `tests/input_items_diff_d2d.py`): the ordinary-input item verbs `caps`, `item equip|unequip|move|identify|drop` and gold deposit/withdraw, plus lockstep, `dump`, `step`, `clock`. These mirror what the player can do with the mouse; they are not cheats, but they widen the control socket (see risk R5 below). U: I did not enumerate every always-on verb against the real game's input rules; the 2026-11-20 differential is the evidence.
* Measured-run refusal exists for paygold, direct equip and vault verbs (S, source comments); not exercised here.
* Not in the line at all: nothing from the bot repo, no bot code, no Wine or injection code (V file list: C++ and Python under `apps/`, `components/`, `tests/`, `tools/emu`, `docs/`).

## 3. Blizzard data and assets (V)

* Added files by extension, whole history of the 160 commits and the tip diff: only `.cpp .hpp .py .md` (tip); history adds also `.inc` (161 touches, all of them files that already exist upstream, V: 0 of 128 touched `.inc`/`.tsv` paths are new), `.png` (14, the icon work), `.patch`, `.sh`, `.xml`. No `.mpq .dc6 .dcc .d2s .d2i .d2x .dll .exe .tbl .dt1 .ds1 .wav` blob was ever added in this range (V `git rev-list --objects` filtered by extension, and `git ls-tree -r` of the tip for the same list: no hits).
* Test sources name `d2data.mpq`, `*.ds1` and similar only as strings; the tests read the tester's own data (V, also 2026-11-07 F6).
* `tests/mon_ais_pace_cases.inc` (game-derived numeric vectors, 2026-11-07 F8) exists in upstream main already (V `git cat-file -e upstream/main:`), so publishing it adds nothing new. The fork's own recorded vectors (`firetower`/`barricadetower` rows with all-zero hash fields, seeds, frame counts) are integer state vectors, not Blizzard text or code (S; a lawyer's call, same as F8).
* Icons: upstream's Freepik skull art was replaced in this line by original pixel art made for d.idle (commits `790e550b5`, `768de7755`, `92a573ce9`, `8f09ae702`; `assets/icon/README.md` states the licence). The 14 PNG adds are those files plus the Steam library art composition. The old Freepik files remain in earlier upstream history, which is upstream's, not ours. The icon files have a "no Blizzard art" statement but I could not verify provenance of the pixel art beyond the commit messages (U).
* Size: largest ours blob is 196 KB (`components/rules/rules.hpp`); nothing binary above 100 KB (V `cat-file --batch-check`).
* Names: "Diablo II", "Lord of Destruction", "Tower Cellar", "Countess" appear as game terms in comments and tests, as in upstream. `LEGAL.md` is upstream's. A public binary bundle needs the distribution duties in the standalone research doc (risk 2 there); that is separate from publishing source.

## 4. Rewrite needs versus publish as-is

| # | Need | Rewrite? | Action |
|---|---|---|---|
| R0 | Existing public `didle/main` is the old lineage; the tip is not a descendant | would be a force-push | NEVER force-push. Publish the line under a NEW branch (`didle/line-20261130`) and move the default branch with the GitHub setting, after the user's go. The old `didle/main` stays as provenance (the README already says older branches are kept) |
| A | 30 `Claude-Session:` trailer lines (private session links) | optional | Decision for the user. Accept (they are not credentials, and the owner already published 5 such commits on `didle/main` on 2026-11-07, S) or strip. Stripping needs a NEW branch from a scratch clone: `git filter-repo --message-callback` (installed on the dev box, V 2026-11-07) changes every commit id, so the tag, the bundle `SOURCE.txt` and every doc that cites a commit must cite the new ids. Recommendation: accept; no rewrite |
| B | `README-DIDLE.md` branch list is stale (names `rebase-20261115` and `didle/main` as default) | no | One follow-up commit on the new branch: describe the line, the flags and the build; branches and tags section points at `didle/line-20261130` |
| C | Wording ("Private fork addition: NEVER upstream", "private lab fork") in 7 to 10 files | no | One follow-up commit; keep the "not for upstream without the owner's go" meaning, drop the word "private" |
| D | Never-run fork CI | no | Section 5; a first red run is expected (U) and fixed by commits, not rewrites |
| E | Personal-mailbox author commits (2026-11-07 F1) | would need rewrite | Not in this line (V, authors list). Never publish `stage/*` or `lab2..lab5` beyond the already-public `lab2-freezeresume`/`lab3-labverbs`; if ever wanted, rewrite on a new branch with the mailmap of fork-publication-scan.md section 3 |
| F | Merge commit `21f573ab4` and 11 other merges carry upstream content | no | Normal; `git log --first-parent` still reads as the fork's integration steps |

Note on "-16534 lines": the diff against current upstream main shows upstream's later commits as deletions because the tip is based on `10cc53438`, 2 days behind `upstream/main` `8d27e38cf` (V merge-base). The next rebase round must precede the first bundle; it is not a publish blocker.

Publish as-is verdict: the tip needs no history rewrite. A + B + C are optional or follow-up commits, not blockers; the blockers are R0 (use a new branch name), the user's go for the push (AGENTS.md: nothing is posted to GitHub without it) and ADR 0003's condition that the GitHub copy stays offered-to-upstream and GPL-3.0-or-later (S, `LICENSE` upstream's).

## 5. Three-OS GitHub Actions plan for the public fork (draft, nothing created)

### 5.1 What exists (V by reading the tip's `.github/workflows/`)

Upstream already ships a mature `ci.yml` and the fork inherits it unchanged (the only change to `.github/` in 160 commits is one line of the PR template, V `git diff --stat`). Its build matrix: `ubuntu-26.04` Linux GCC, `macos-latest` Clang (arm64), `macos-15-intel`, `windows-latest` MSVC x64, `windows-11-arm` MSVC ARM64. Dependencies per OS:

| OS | SDL3 | OpenAL | zlib | bzip2 | Others |
|---|---|---|---|---|---|
| Linux | apt (`libsdl3-dev` family, see the workflow's package list) | apt `libopenal-dev` | apt | apt | cmake, ninja, pkg-config, libcurl, Qt6 base for the launcher, FFmpeg built by a cached step |
| macOS | `brew install sdl3` | `brew install openal-soft` | system / brew | system | `qtbase`, `stormlib`, cmake, ninja |
| Windows x64 | libsdl-org VC dev zip `SDL3_VERSION 3.4.16` | prebuilt `soft_oal.dll` `OPENAL_VERSION 1.25.2` (x64) | vcpkg (with StormLib) | vcpkg | BtbN FFmpeg `ffmpeg-n9.0.1` shared, Qt6 via the pinned install-qt action (v4.3.1), Ninja, `ilammy/msvc-dev-cmd` |
| Windows ARM64 | same SDL3 zip | vcpkg `openal-soft` with `tools/vcpkg-ports` overlay for MSVC 14.52 | vcpkg | vcpkg | Qt arm64 |

Steps: change filter (`changes` job skips docs-only pushes), apt/FFmpeg/ccache caches, configure (`cmake -S . -B build -G Ninja`, `D2D_WERROR` default ON), build, `ctest`, package (`cmake --build build --target package`: `.dmg`, `.tar.gz`, `.zip`), Windows package architecture check with `dumpbin`, Sentry debug upload only on tags and only if `SENTRY_AUTH_TOKEN` is set, artifact upload on push (14 days main, 90 days tag), clang-tidy in three shards on pull requests only. Other workflows: `guard.yml` (`pull_request_target`, PR guard), `coverity.yml`, `gaps.yml`, `tools.yml` (Python tests), `cache-cleanup.yml`.

### 5.2 What the fork must change (the plan)

1. **Trigger branches.** `ci.yml` runs on `push` to `main` and tags and on pull requests. The public repo's default branch is not `main` (it is `didle/main`, and the new line is `didle/line-20261130`). Add the fork's line branches to `on.push.branches` (`didle/**`) so a push builds and uploads artifacts; keep `pull_request`. Without this the first push builds nothing (V by reading the trigger block).
2. **Fork-only workflow file `.github/workflows/fork-release.yml`** (new file, so merges from upstream stay conflict-free): `on: push: tags: ['didle-*']` and `workflow_dispatch`; `needs` the same matrix by calling `ci.yml` as a reusable workflow (`workflow_call`: requires adding `workflow_call:` to `ci.yml`'s triggers: a one-line patch to an upstream file, so keep it a separate commit that rebases cleanly) or by copying the matrix once. Job: download the per-OS artifacts, compute SHA-256 sums, create the GitHub release for the tag with the three packages, a `SOURCE.txt` naming the tag's commit, and the licence notices. No signing in the beta (decision D7 of the standalone doc).
3. **Matrix scope.** Required for the standalone first slice: Linux GCC, Windows x64 MSVC, macOS arm64 Clang (the brief's three). Keep macOS Intel and Windows ARM64 as `continue-on-error: true` for the first month (macOS minutes count 10x, S in the workflow comment), then promote or drop.
4. **Warnings.** First runs on the fork use `-DD2D_WERROR=OFF` (the repo's own option; standalone doc risk 1), so a newer compiler warning in fork-only code does not block a release; re-enable once green. The fork adds about 10.8 k lines on top of upstream (S standalone doc), and `fix/F14-msvc` shows an MSVC unused-helper break in a fork test (not in the tip, V), so expect a red Windows run first (U).
5. **Tests on the fork's code.** `ctest` covers upstream's C++ tests. The fork's `tests/*_d2d.py` drive the built `d2d` and need the game data; they must NOT run on GitHub runners (no Blizzard data there, and none is to be uploaded). Add a Linux-only smoke step that starts `d2d --help` and `d2d --devctl` without data and checks the flag defaults: assert `--lab-verbs`, `--item-verbs`, `--read-combat`, `--vault-verbs`, `--vault-pay` print as off, and that `debug spawn` returns `err lab verbs off` (U: needs a data-less control-socket start; if d2d refuses to start without data, make the check a `--help` grep only).
6. **Secrets.** None required. `SENTRY_AUTH_TOKEN` is read only on tags and only if set; leave it unset on the fork so no crash-report upload goes to the upstream maintainer's Sentry project (V: the step exits 0 with a notice when empty). Check that the compiled-in public DSN path does not send reports from our binaries: the DSN comes from `SENTRY_DSN` at runtime (V `main.cpp:230`), so a bundle must not set it.
7. **Actions policy.** Pin third-party actions to commit SHAs in the fork's own workflow (upstream already pins `gha-setup-ninja`; the others use tags, which is upstream's choice). Set `permissions: contents: write` only on the release job. Disable `pull_request_target` workflows (`guard.yml`) on the fork, or leave them: they run the base branch's code and have a read-only token (V comment), but they have no purpose without upstream's label workflow.
8. **Cost control.** `concurrency` already cancels superseded PR runs; add the same `cancel-in-progress` for the line branch. Artifacts 14 days for pushes, 90 for tags as upstream.
9. **First-run checklist** (needs the user's go for the push, so not run): push the branch, watch the three jobs, fix red steps with commits on the line branch, then tag `didle-line-20261130-rc1` and confirm the release job attaches `d2d-Linux.tar.gz`, `d2d-Windows-AMD64.zip`, `d2d-macOS.dmg`.

Dependency gaps to verify at the first run (U): bzip2 comes through StormLib and vcpkg on Windows and through the system on Linux/macOS; if StormLib is not found on Linux, the CMake `FetchContent` of `ladislav-zezula/StormLib` (V `components/mpq/CMakeLists.txt:47`) builds it, which needs bzip2 and zlib dev headers in the apt list.

### 5.3 Risks specific to publishing the CI

* A public repo's Actions run for anyone who forks and PRs; `pull_request_target` workflows are the risk class, so keep `guard.yml` read-only or disabled.
* Release assets are the first public binary of a bot-driven fork; standalone doc risks 2 and 3 (distribution duties, antivirus heuristics) apply before the first tag release, not before the branch push.

## 6. Commands I would run (NOT run; need the user's go)

```
cd ~/d2d-lab/fork/src
git fetch <forge-remote>
# the branch with the reword and README follow-ups (section 4 B, C), built on the audited tip:
git switch -c didle/line-20261130 <forge-remote>/didle/rebase-20261130
#   ... commit README-DIDLE.md update, wording fix, CI trigger patch (5.2 items 1, 2) ...
git push didlegh didle/line-20261130
git tag -a didle-line-20261130 -m "d.idle line on upstream 10cc53438" HEAD
git push didlegh didle-line-20261130
# only after a green three-OS run and the user's go: the GitHub default branch setting
# (gh repo edit shatteredeagle/d2d-didle --default-branch didle/line-20261130)
```

If the first public push is wanted before the follow-up commits, use the audited tip exactly: `git push didlegh <forge-remote>/didle/rebase-20261130:refs/heads/didle/line-20261130` (no force flag; it is a new ref, so it cannot overwrite anything). Same-day rule (private fork, AGENTS.md): the follow-up commits are pushed to the forge remote the same day.

## 7. Open items

* Decision A (session trailers: accept or strip).
* Decision B: which public repo is "the public fork" (`d2d-didle`, recommended, or a branch on `d2decomped`).
* First three-OS CI run: not done, U; expect fixes.
* gitleaks / trufflehog second opinion: not installed on the box (U); can run on the worker host before the push as a belt-and-braces step.
* Rebase onto `upstream/main` `8d27e38cf` before the first bundle (the line is 2 days behind).
