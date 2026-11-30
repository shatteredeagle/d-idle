# Licence checklist for the standalone d.idle bundle (2026-11-30)

> status: research for the user's one-time read before the first public bundle (card licchk, decision D8). Docs only. **This is NOT legal advice.** It is an AI agent's reading of licence texts and our own docs; a lawyer or a GPL-literate reviewer should confirm the items in section 8 before the first public binary. Target: classic 1.14d, not D2R (nothing here is D2R-only).

Tags: **V** = verified by me from a primary source I fetched or a file I read (cited); **U** = unverified, from memory or from a doc I did not re-check. Inputs: [standalone-app-2026-11-30.md](standalone-app-2026-11-30.md) (section 3) and the fork publication audit (`fork-publish-audit-2026-11-30.md` on branch `agent/forkaudit`), plus `docs/d2d-container/gpl.md`.

## 0. The short version

1. The bundle is a **GPL-3.0-or-later bundle**. d2d is GPL-3.0-or-later (V upstream SPDX headers, `docs/d2d-container/gpl.md`); our repo is GPL-3.0-or-later (V `LICENSE`, per the standalone doc). Whether the Go launcher counts as a separate work no longer matters legally: both sides are GPL, so we owe full source for both either way.
2. Before any binary leaves: the **exact d2d source must be public** at a tag, with the build recipe, and the bundle must say where (section 3).
3. Ship the licence texts and a notices file for every third-party library (section 2).
4. Ship **nothing from Blizzard** and do **nothing with Battle.net** (section 5).
5. Only the lawyer questions in section 8 are open.

## 1. What must be inside the bundle (per OS)

| # | Item | Why | Tag |
|---|---|---|---|
| 1 | `licenses/GPL-3.0.txt`, the full text | GPLv3 section 4 and 6 ask for the licence to travel with the program | U (my reading of GPLv3; the standalone doc fetched the text) |
| 2 | `licenses/` one file per third-party library (SDL3, OpenAL Soft, zlib, bzip2, plus StormLib, CLI11, and the Bink-only FFmpeg if linked into d2d) with its copyright line and licence text | zlib-style and BSD-style licences require the notice to be kept in binary distributions; LGPL needs its text | V for SDL3 and zlib wording (section 2); U for the rest |
| 3 | `NOTICE` or `THIRD-PARTY.txt`: one table, library, version, licence name, upstream URL | one place a human reads | convention |
| 4 | `SOURCE.txt`: exact source locations and versions (section 3) | GPLv3 section 6 | U |
| 5 | `VERSION` or `didle --version` printing: bundle version, **d2d fork tag and full commit hash**, launcher commit, build date | ties each binary to its source; the fork audit already plans an annotated tag `didle-line-20261130` so `SOURCE.txt` cites a commit that is on the remote (V fork audit, line 27) | V (plan), the print itself is to build |
| 6 | `README` first lines: what it is, "you must own Diablo II and supply your own game files", "unofficial, not affiliated with Blizzard" | section 5 | convention |
| 7 | Unmodified licence headers (SPDX lines) in source we publish | upstream keeps `SPDX-License-Identifier: GPL-3.0-or-later` on every file (V `docs/d2d-container/gpl.md`); our patches are new files or edits in that tree and keep it | V |
| 8 | The libraries as shared files with their own licence files, **replaceable by the user** (OpenAL Soft in particular, section 2) | LGPL wants the user able to swap the library | U |

Build the shipped d2d with `D2D_GAME_ONLY=ON` and an empty Sentry DSN so nothing phones home (V standalone doc section 3.1, citing upstream `CMakeLists.txt` and our Dockerfile). A bundle that sent crash reports to the upstream maintainer's project would be a privacy and relations problem, not a licence one.

## 2. Third-party libraries

Plain summary, then detail. "Redistributing the binary" is what the bundle does.

| Library | Licence | What the licence asks of us | Tag |
|---|---|---|---|
| SDL3 | zlib licence | Keep the copyright notice and the licence text with the source; for binaries a notice in documentation is the courtesy the licence does not strictly require, we ship it anyway. Do not claim we wrote it. | V: fetched `LICENSE.txt` from the SDL repository, text begins "Copyright (C) 1997-2026 Sam Lantinga ... provided 'as-is', without any express or implied warranty" (zlib-style) |
| zlib | zlib licence | Same shape as SDL3: no warranty, altered versions marked as such, notice not removed from source | V: fetched upstream `LICENSE`, "provided 'as-is' ... (C) 1995-2026 Jean-loup Gailly and Mark Adler" |
| OpenAL Soft | LGPL (the repository ships a `COPYING` that is the GNU Library GPL v2 text; its README calls it LGPL-licensed) | Ship the licence text and its source or a source offer for the library; keep it a **separate, replaceable shared library** (`.so`, `.dll`, `.dylib`), not statically linked into d2d, so a user can substitute a modified build. Its bundled HRTF data is derived from the SADIE II database under Apache-2.0. | V: fetched `COPYING` (header "GNU LIBRARY GENERAL PUBLIC LICENSE Version 2, June 1991") and the README ("LGPL-licensed", SADIE II / Apache-2.0 remark). Which LGPL version the linked build uses: U |
| bzip2 | permissive BSD-style licence (bzip2 and libbzip2 licence) | Keep the copyright notice and the three conditions (no misrepresentation of origin, altered versions marked, notice kept) | U: I did not retrieve its text in this run (the one URL I tried returned 404). Fetch the file from the exact package used, not from memory |
| StormLib | MIT | Keep the copyright and permission notice | U (from `docs/d2d-container/gpl.md`, tagged U there). The standalone doc says today's fork build does not link it dynamically; check whether it is linked statically or fetched at build time (the fork audit notes a CMake fetch path) |
| CLI11 | BSD-style | Keep the notice | U |
| FFmpeg, built Bink-only | LGPL if built without `--enable-gpl` | The earlier container doc says the configure line has no `--enable-gpl` (V by that doc's own reading of a file); then the LGPL duties apply: licence text, source or offer, replaceable if dynamically linked, and if **statically** linked into d2d the user must still be able to relink, which is easiest met by shipping the object files or by shipping d2d's complete source, which we do under GPL anyway | S; whether d2d links FFmpeg at all in the shipped build is U |
| Upstream icon art (Freepik) | Freepik licence, not a software licence | The fork replaced the window icon with original pixel art (V fork audit, commits named there, `assets/icon/README.md` states the licence). Whether any Freepik artwork remains **inside the shipped binary** is U (standalone doc 3.1) | U |
| sentry-native, crashpad | MIT / Apache-2.0 | Only if linked. `D2D_GAME_ONLY=ON` leaves them out | U |

Build once, verify, then write the notices file from the actual shared libraries the bundle holds. Practical method: run `ldd` (Linux), `otool -L` (macOS) or `dumpbin /dependents` (Windows) on `d2d`, list every library that ships, and give each one a licence file. A library you do not ship (the Ubuntu base libs such as libc, libstdc++, libgcc_s) is the user's system library and needs no notice from us.

The Go side: our Go programs use the standard library only (V standalone doc). The Go runtime is BSD-3-Clause and ends up inside every Go binary; including its licence text in `licenses/` is cheap and customary (U).

## 3. The source offer: what to ship and how to word it

What GPLv3 section 6 offers as options (the standalone doc fetched the text from gnu.org and quotes 6(d), V): ship the source with the binary, or offer it from a network server, with clear directions next to the binary, and keep offering it as long as the binary is offered. A written offer valid for **at least three years** is the 6(b) route for physical media (U: the grep for that phrase in my fetch returned nothing, so I am citing it from memory). We take the network route: it is the one a download page fits.

Checklist:

1. **Make the source public first.** The public repository is `shatteredeagle/d2d-didle`. The fork audit found its `didle/main` is on an older lineage and that updating it would be a force-push (V fork audit). Per D8, publish the shipped line as a **new branch** with an annotated tag, no force-push. Nothing is posted to GitHub without the user's go (V `AGENTS.md`).
2. **Tag each release in both repos**: the fork repo (d2d, patches, build recipe) and the bot repo. `VERSION` in the bundle names both tags and hashes.
3. **Corresponding Source includes the build recipe**: CMake flags (`D2D_GAME_ONLY=ON` and the others), dependency pins and versions, the CI workflow or script that produced the binary (U: GPLv3 definition of Corresponding Source includes scripts to control compilation; the earlier container doc says the same in its own words, S). Keep these in the tagged tree, not only on a CI runner.
4. **Source offer must stay up** as long as the binary is downloadable. Do not delete old tags or branches. If a release is withdrawn, withdraw the binary link first.
5. **Same place as the binary where we can**: CI in the public fork builds the binaries from the tag and attaches them to a GitHub release, so source and binary share one address (this is the plan in the standalone doc, V). This is the easiest way to satisfy "clear directions next to the binary".
6. **If the bundle is hosted somewhere other than the repo**, the download page needs the source link on the same page.

Suggested wording for `SOURCE.txt` and the download page (placeholders in angle brackets):

```
d.idle bundle <bundle-version>

This bundle contains two programs.
  - didle (the launcher and bot), GPL-3.0-or-later.
    Source: <public bot repo URL>, tag <bot-tag>, commit <bot-commit>.
  - d2d (the game engine), GPL-3.0-or-later, our modified version of
    d2decomped by psi29a.
    Source: https://github.com/shatteredeagle/d2d-didle, tag <d2d-tag>,
    commit <d2d-commit>. The build recipe (CMake options, dependency
    versions, CI workflow) is in that tag.
Third-party libraries and their licences are in licenses/ and THIRD-PARTY.txt.
You can get the source for everything in this bundle at the addresses above.
We will keep these addresses available for as long as we offer this bundle,
and for at least three years after we last distribute it.
You can change and rebuild the programs and replace the shared libraries
(for example OpenAL Soft) in this folder with your own.
d.idle is an independent project. It is not made by or connected to Blizzard
Entertainment. You must own Diablo II: Lord of Destruction and supply your own
game files. This bundle contains none of Blizzard's files.
```

The three-year line is a conservative promise (U on whether the network route requires it; it costs nothing to keep).

## 4. How to describe the two-program boundary

Say what is true and nothing stronger. Facts: the launcher starts `d2d` as a **separate child process** and talks to it over a local control socket, as `d2bot --managed` does (V standalone doc, section 0 and 2). Our Go code is not linked to d2d, no cgo, no shared address space.

Do:
- Describe them as "two programs in one download: the launcher and bot, and the game engine, which talk over a local socket".
- State that **both are GPL-3.0-or-later** and the source for both is public.

Do not:
- Say the process boundary "keeps the bot outside the GPL" or is "a legal shield". The FSF FAQ treats programs that communicate through pipes, sockets and command-line arguments as normally separate programs, while modules in one executable or one address space are one program, and GPLv3 section 5 says an "aggregate" of separate independent works on one medium does not extend one licence to the other (V, both fetched from gnu.org by the standalone doc). That helps a reader understand the structure, but the FAQ itself says the answer depends on how intimate the communication is (U, my reading; not re-fetched). Because we are GPL on both sides, we do not need the argument. Keep the boundary for engineering and as the repo rule, as the standalone doc already says.
- Claim the bot "does not use any d2d code". It does embed d2d's verb names and text formats (S `docs/d2d-container/gpl.md`), which is why a single consistent GPL is the safest position.

One-sentence line for the README: "The launcher and the engine are separate programs that talk over a local socket; both are free software under the GPL, and the source for both is linked below."

## 5. What is NOT allowed

| Rule | Basis | Tag |
|---|---|---|
| No Blizzard files in the bundle, the repos, CI caches, release assets, or the updater: no MPQ archives, `Game.exe`, patch installer, extracted data tables, art, sound, text dumps | standalone doc 3.2 and `AGENTS.md`; no licence lets anyone host them | V (our rule) |
| Nothing Blizzard-owned downloaded from GitHub or any host we run | standalone doc 3.2 | V (our rule) |
| No Battle.net: nothing connects to it, the app works offline single-player | `AGENTS.md` ("an offline tool", "do not add anything that talks to Battle.net") | V (our rule) |
| The optional 1.14d patch installer may only come from Blizzard's own server by the user's own action, and only as a user decision (D5) | standalone doc 3.2 | V (our doc) |
| No Blizzard logos, the Diablo logo or box art, in the icon, splash, page or release notes | trademark practice | U |
| Name: say "for Diablo II: Lord of Destruction" as a plain factual description; do not name the product "Diablo ..." or imply endorsement | trademark practice | U (lawyer item) |
| No Freepik artwork in the bundle unless its terms allow redistribution in a binary | upstream `LEGAL.md` (V per standalone doc) | U for what remains in the binary |
| Crash reporting off, DSN empty | section 1 | V (config) |
| No secrets, private hosts, home paths or personal names in anything we publish (`go run ./cmd/leakcheck -mode fail`) | `AGENTS.md` | V (our rule) |
| No restrictions added on the recipient (for example "no commercial use", "no modification", "do not redistribute") in the README, EULA or download page | GPLv3 "no further restrictions" | U (my reading) |

The lab-only verbs and cheat gate: the fork audit read the tip's source and found measured-run refusals exist; the public bundle should ship them off (U, decide when building the release config).

## 6. What the bot repo licence must say

Today `LICENSE` is GPL-3.0-or-later (V per the standalone doc; ADR 0010). The earlier container doc said "no LICENSE" and is out of date on that point (V: it predates the licence decision). For the bundle:

1. Keep `LICENSE` as the full GPL-3.0 text and add a one-line statement in `README` that the project is "GPL-3.0-or-later". Per-file SPDX headers on Go files: optional but cheap (U).
2. Add a `NOTICE`/`THIRD-PARTY.txt` that credits the d2d upstream (d2decomped by psi29a) and the libraries, and says the d2d engine is modified and distributed under its own GPL licence.
3. State the Blizzard disclaimer once (section 3 text) and that no game files are included.
4. Keep the "offered to upstream" condition of ADR 0003 for the fork (S per the fork audit): the public fork stays GPL-3.0-or-later.
5. Contributions: the repo is GPL; a contributor's patch is GPL. If you ever want to relicense or dual-license, you would need every contributor's agreement or a CLA (U). Decide now if that matters.
6. Keep the Blizzard-related stance of `docs/research/legal-note.md` in view; this checklist does not change it (S standalone doc).

## 7. Per-OS notes

- **Linux (first)**: ship the shared libs `d2d` needs beyond the base system (SDL3, OpenAL; the standalone doc lists `libSDL3`, `libopenal`, `libz`, `libbz2` and base libs, V `ldd` on the fork build). Use an rpath or a launcher script to prefer the bundled copies. Base libs (libc, libstdc++, libm) are not shipped.
- **Windows**: shipped DLLs are SDL3 (zlib licence), OpenAL Soft (LGPL; the upstream CI uses a prebuilt `soft_oal.dll`, V fork audit table), plus the C++ runtime DLLs if redistributed (Microsoft's redistribution terms, U). Keep OpenAL a separate DLL.
- **macOS**: dylibs from Homebrew carry their own licences; repackaging them into a `.app` or `.dmg` makes us the redistributor (U). Code signing and notarisation are separate from licence; an unsigned bundle is allowed under the GPL but will be flagged by Gatekeeper (S standalone doc risk 3). The Apple Developer terms, if you sign, are outside this checklist.
- **Mac App Store or any app store**: the GPL is widely read as in conflict with store terms that add restrictions (U). Do not use a store without the lawyer.

## 8. Open questions only a lawyer can answer

1. Is a bundle where the launcher starts d2d as a child process one combined work or an aggregate? (Not blocking, because both sides are GPL; matters only if the user ever wants a different licence for the bot.)
2. Is a GitHub release page plus a tagged repository enough as a "source offer", and for how long must it stay up? Is the three-year line right for network distribution?
3. Does statically linking Bink-only FFmpeg and OpenAL Soft into d2d (if the build does) meet the LGPL relinking duty through d2d's own source, or must we ship object files?
4. Any remaining Freepik material inside the binary or the repo history, and what does the Freepik licence require for a redistributed binary?
5. Blizzard: exposure from distributing a tool that automates Diablo II (even offline against a re-implementation), use of the words "Diablo II" and "Lord of Destruction" in the product description, and the Blizzard EULA's effect on a download page that sends people to their own copy. A public download raises visibility, not the legal position (U, as the standalone doc says).
6. Microsoft Visual C++ runtime redistribution, macOS dylib repackaging, and app-store distribution (all U above).
7. Who reviews GPL compliance before the first public binary; the question is open since ADR 0003 and is D10 in the standalone doc (V). A named reviewer or a written waiver is the decision.

## 9. The one-page pre-release tick list

- [ ] Public d2d source branch (new branch, no force-push) and annotated tag exist; user gave the go to publish.
- [ ] Bot repo tagged; `VERSION` prints both tags and commit hashes.
- [ ] d2d built with `D2D_GAME_ONLY=ON`, empty Sentry DSN, release config (lab verbs off).
- [ ] `licenses/` holds GPL-3.0 and one file per shipped library (checked against `ldd` / `otool -L` / `dumpbin`).
- [ ] bzip2, StormLib, CLI11 and FFmpeg licence texts taken from the exact versions built (all U here).
- [ ] OpenAL Soft is a separate replaceable library file.
- [ ] `SOURCE.txt` and download page carry the source offer (section 3 wording).
- [ ] README: Blizzard disclaimer, user supplies the game, no Battle.net, GPL statement.
- [ ] No Blizzard asset, logo or Freepik art; leakcheck passes.
- [ ] Section 8 reviewed by a person (D10): named reviewer or written waiver.
