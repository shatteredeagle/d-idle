# Fidelity findings and upstream: how to share them with a wider group

> status: research, 2026-12-06, card `fidupstream` (docs only; no code, no posting, nothing sent to GitHub or Discord). Question from the owner: our fidelity matrices compare game.exe 1.14d with d2d (psi29a/d2decomped); what is the best way for more people to use them, and how should they connect to upstream? Targets classic 1.14d; D2R is not involved.
> Tags: V = fetched or read this session (source named), S = secondary or a statement by someone else, U = unverified or inference. Read-only GET calls through `gh api` and one `curl` of the public gap map; nothing was written anywhere outside this repo. This page does not propose any change to upstream's AGENTS.md (owner instruction).

## 1. How upstream is organized

### 1.1 Repository, tracker and review (V unless noted)

- Repo `psi29a/d2decomped`, GPL-3.0, 103 stars, 14 open issues. Issues enabled; Discussions, Projects and Wiki all disabled (`gh api repos/psi29a/d2decomped`: `has_issues true`, `has_discussions false`, `has_projects false`, `has_wiki false`; the discussions endpoint answers "disabled for this repo").
- Labels (17): `trace`, `oracle`, `port`, `test`, `netplay`, `documentation`, `platform`, `accessibility`, `bug`, `enhancement`, `question`, `help wanted`, `good first issue`, `duplicate`, `invalid`, `wontfix`, `security-reviewed` (maintainer only). Most issues carry no label at all; labels are used mainly on PRs (AGENTS.md section 6).
- No issue templates (`.github/ISSUE_TEMPLATE` does not exist). There is a PR template (`.github/pull_request_template.md`): What changes, Evidence from game.exe (address table), Claims (a batch only; one row per commit), How to re-check, Screenshots, Checklist, `Agent: <name>`. `CODEOWNERS` gives the maintainer `/tools/`, `/.github/`, `/AGENTS.md`, `/CONTRIBUTING.md`, `/LEGAL.md`. `tools/pr_guard.py` runs on every PR; CodeRabbit comments as an AI reviewer, not a gate.
- Contribution doc: `CONTRIBUTING.md` offers three kinds of work: play and report (an issue with what you did, what the original does, `d2d.log`, a screenshot), trace a claim (a PR with one claim and the address that proves it, or a batch from one subsystem), fix or port (a PR with a test). It says plainly: "When nothing's left, the map says DONE. What remains then is playing and reporting where d2d differs from the original." Questions go to the Discord (invite link in CONTRIBUTING.md, last line).
- `AGENTS.md` section 5 (evidence): game.exe 1.14d is the ground truth; other projects (OpenDiablo2, D2MOO, Redivivus, community specs) "can confirm a reading, never replace one"; a claim from another project is a lead tagged `// unverified (source: ...)` and listed in `unverified.md`; evidence is something another person can re-check (address, call site, table offset, assert string); one claim per PR, or a batch from one subsystem with one claim per commit; one open PR per file; a match with game.exe "needs an oracle" (`tools/emu/<name>.py`, in the same PR; CI has no game.exe, so the maintainer runs it before merging). Section 4 step 3: pick one task from the gap map.
- Legal: `LEGAL.md` and AGENTS.md section 2: no MPQ data, `game.exe`, Ghidra project, decompiled C or `game-strings.tsv` in the repo; quoting one address or one assert string as evidence is fine.

### 1.2 Where research lives in the tree (V)

- `docs/research/re/` holds the findings, one file per subsystem (more than 60 files in the first listing, for example `combat.md`, `drlg.md`, `drops.md`, `skills.md`), plus the address tables `game-functions.tsv` and friends, and three numbered registers: `todo.md` ("What's left for classic": kind build/trace/exact/check, a "Seen" column, numbered rows never renumbered), `deviations.md` (intentional differences, behind `--toggle`), `bugs.md` (game.exe's own bugs, with a confidence level), `unverified.md`, `stubs.md`. Also `act1-gaps.md` (a ponytail triage), `act1-end.md`.
- `docs/PLAN.md` is maintainer-only: "Leave `docs/PLAN.md` alone" (AGENTS.md section 6).
- The gap map (https://psi29a.github.io/d2decomped/, built by `tools/gaps.py`, published after each push to `main`) shows every game.exe function as untouched, cited, oracle, ported or verified, plus gaps, a frontier, and credits. `gaps.json` and `functions.tsv` are public; `gaps.py --issues` pulls open issue titles and labels into the map (V: `tools/gaps.py` lines 338 to 345). Credits count commit authors plus `Reported-by:` and `Traced-by:` trailers.
- Doc rules include "No counts by hand" (name the command that prints them) and "Research notes go in `docs/research/re/<subsystem>.md`".

### 1.3 How issues and PRs look in practice (V, sample read 2026-12-06)

- The owner's account (shatteredeagle) is already the largest outside contributor: 37 of the last 100 closed-and-merged PRs, ahead of the maintainer (25), Dravis (21), tnxgalaxy (9), chuckado (7). (V: `pulls?state=closed&per_page=100`, grouped by author.)
- Our issue style, accepted without comment: titled as a behaviour plus its address, for example #975 "The Countess's fire wall takes the target's spot when it fires, not at the cast's start (FUN_005c9ea0)", #969, #967. Body: "What differs", "Where", "Found during ...", `Agent: Claude Code`. They carry no labels and no comments; #975 (opened 2026-12-05 22:59) closed 2026-12-06 10:27 together with the PR that fixed it (#978, +314/-13, 8 files). A deviation issue is therefore a work item the maintainer or we close with a fix PR within hours to a day (V timestamps).
- Merged PR sizes vary from +47/-8 (#958, a citation fix) to +329 (#972, 14 files); the maintainer's own #987 is +4223 (code, oracle and tests, labelled `oracle`, `port`). PRs are mostly unlabelled in the API list except the maintainer's. Titles are subsystem prefix plus claim, with the address in parentheses.
- The maintainer's own PR #987 body already says: "This is the 'Cadence' layer the Act 1 fidelity dashboard marked as differing for Griswold, Smith and Andariel" (V, PR #987 body). So he has seen and uses our Act 1 fidelity output as a pointer, without a link. This is the strongest sign that a findings feed is welcome. (How he saw it is U; our earlier issue and PR texts are the likely path.)
- PR #921 is the maintainer's own "docs: modding and automation plan (design draft)" (closed, 364 lines, one file), not ours; the owner's team commented on it as "the biggest outside consumer of d2d's automation surface" (V, issue comment). Issue #849 (ours, a proposal for a small opt-in API) was answered by the maintainer at length and kept open: devctl stays a dev tool, "We don't want to stop at no", discussion moved to #921 (V). This shows his pattern: he answers substantive proposals in the issue, then points to his own design doc.
- Issue #83 (the play bot, "Play bot: play Acts 1 to 4 by clicks only and list the real gaps") is his own open `enhancement, help wanted` issue. Its closest relevant statement came when a contributor offered to build it: "I would really like to focus on tracing as much as we can. This has more of an impact than being able to play through acts at the moment. The bot becomes important in later stages when trying to find original diablo2 bugs." (V, issue #83 comment.) Our fidelity matrices are exactly the "later stage" input to that, but the maintainer's current priority is tracing claims, so any artifact should arrive as traced claims, not as a list of playtest symptoms.
- Not present upstream (V): any file named "fidelity"; the gap map has no "differs from game.exe in play" view, only the `todo.md` kind `check`/`exact` rows. The word "fidelity" appears in README.md and todo.md only in prose.

### 1.4 The Discord (S)

CONTRIBUTING.md names a Discord for questions, and `todo.md` row 37 says a player asked there (2026-11-27). Contents, channels and rules of that server were not read (not reachable without joining; owner instructed no posting). Treat as a chat channel only, with no durable record.

### 1.5 Sibling projects and how they track research (V, README and listing only)

- D2MOO (ThePhrozenKeep/D2MOO, MIT, 214 stars): issues on, 23 open, a wiki, a `doc/` folder. A reimplementation with D2.Detours patching, aimed at modders. Not read beyond metadata (U for its issue practice).
- Redivivus (jaenster/redivivus, MIT): a byte-matching decompilation of game.exe 1.14d ("Not a reimplementation"); issues on, 6 open, Discussions off. Issues are per function, titled by address and name (for example "#1160 [win 0x0064fc60, mac 0x001834c5] DRLGPATH_CalcDirectionVector ..."), mostly filed by one contributor; it has `BYTE-MATCHING.md`, `docs/`, `progress/` directories. A per-address issue format that matches d2d's own `FUN_` habit.
- `Nugwa628/114d-automated-test-suite` (MIT, issues on, 0 open): runs the same scenario in game.exe and Redivivus under Wine and records server state per tick, first differing tick and field. Its design is the closest to our same-save probe. Its README says the suite complements Redivivus's per-function byte matching.
- `d2-recon` (cited in our prior art register, `docs/research/priorart/reading-queue-2026-12-05.md`) was not re-fetched this session; its tracking practice is U.
- Common pattern (V for the three read): research is tracked in plain GitHub Issues keyed by function address plus markdown docs in the tree; no project uses Discussions or a Projects board.

## 2. Options

Constraints applied to every option (V, our files): nothing goes upstream without the owner's go (decisions.md, ADR 0003 and its 2026-11-07 amendment; `docs/process/upstream-pr-standard.md` section 8); no game data or decompiled code in any public repo and GPL stance of the maintainer (clean reimplementation, own wording, quote at most one address or assert string); a claim without an address-anchored proof is not a "claim" in upstream's vocabulary (upstream-pr-standard.md sections 2 and 7); the fork `d2d-didle` is already public and offered to upstream (decisions.md 2026-11-07).

### Option A. A `docs/fidelity` directory in our public fork, with a generated index

Our matrices, charts and per-act audits are republished in the d2d-didle fork under `docs/fidelity/` (README, one page per act, the chart JSON, an index of rows by layer and by status). Written from the fidelity docs, scrubbed for owner names, hosts and any private path.

- Who uses it: anyone who finds the fork; the maintainer and contributors if we link it from an issue; our own agents. Readers get a place to browse without GitHub tracker noise.
- Effort: low to medium (a scrub-and-copy step per act, plus a README; the generator work is optional).
- Maintainer burden: none; it is not in his repo.
- Relationship risk: very low. Falls inside what the owner has approved (docs in our repo and the public fork). The one watch item is wording: a page that reads like a list of upstream's mistakes can sour; keep it factual and per-claim.
- Fit with their practice: partial. His own practice puts research under `docs/research/re/` in the main repo and the gap map on GitHub Pages; a fork directory is invisible to his tooling. It will not appear on his gap map. (U: whether he would accept a link.)
- Weakness: no feedback loop and no discoverability; it stays our site.

### Option B. One tracking issue per act (checklist) in upstream, each row linking to a per-deviation issue only when it has a traced address

A single issue "Act N: monster fidelity audit against game.exe 1.14d", body is a checklist grouped by layer (placement, stats, skills, AI, cadence, drops), each line a one-sentence deviation with its `FUN_` address and the evidence command. Rows that grow into a proof get their own issue (our existing style, `behaviour (FUN_xxxxxxxx)`) and then a PR; the checklist ticks when that issue closes.

- Who uses it: the maintainer (a queue), other tracers (`help wanted`, `trace` label), players who want to see what differs.
- Effort: medium; first issue about a day (scrub plus format), then maintenance by us as claims close.
- Maintainer burden: low per issue (he already reads our issues); a long checklist is a list he may feel obliged to answer. Use one issue per act, not 40.
- Relationship risk: low to medium. It is a new, large artifact in his tracker, and "a list of rows nobody traced" is exactly what AGENTS.md says to treat as a lead, not a claim (section 2 "A note in the repo is a lead too"). Rows without an address would read as noise. Checklist rows must each carry an address and a re-check command, or be left out.
- Fit: good. Issues are enabled and used, checklists need no new feature, the `trace` label exists, our issue style is accepted. The gap map can count them (`gaps.py --issues`).
- Needs the owner's go to post (per file below).

### Option C. Findings as docs inside upstream's tree (`docs/research/re/`), delivered as normal trace PRs

Do not create a fidelity directory. Each audited behaviour either becomes a claim PR or batch (what we already do, with oracle in `tools/emu/`), or a row in `todo.md` (kind `check` or `exact`, with Seen) and, for intentional gaps, `deviations.md`. A per-act batch PR per subsystem (monster AI, cadence, drops) is the allowed batch shape ("Claims may come as a batch", one commit per claim).

- Who uses it: the maintainer and every contributor who reads `todo.md`; the gap map picks up cited addresses automatically.
- Effort: high per claim (differential oracle, 100k cases, verifier, per `upstream-pr-standard.md`), but the work is already our process.
- Maintainer burden: it is the format he asks for; review is the cost (a `tools/` change needs his CODEOWNERS review). Only one open PR per file.
- Relationship risk: lowest of the upstream options; it is exactly "Trace a claim" and we are already the top external author.
- Fit: best. Limits: only rows with a complete proof move; rows still U (about the matrix's "no verification" bucket) have nowhere to go except `todo.md`, which he curates (PLAN.md is his alone).
- Needs the owner's go per PR (existing rule).

### Option D. A public site or the fork's wiki / GitHub Pages dashboard

A static site (the existing chart JSON rendered as an act-by-act dashboard) hosted on the fork's GitHub Pages or a wiki.

- Who uses it: players, streamers and the d2d community who want to see "how close is d2d"; gets the widest reach per hour of effort once built.
- Effort: medium to high (a viewer for the chart JSON, scrub, hosting, keeping it current).
- Maintainer burden: none unless he links it.
- Relationship risk: low, but the headline "d2d is X percent wrong" could land badly. The gap map's own README disclaimer is the model: "not a measure of gameplay completeness or a guarantee of correctness".
- Fit: the maintainer already runs a Pages site (the gap map); a second site that covers a different axis (behaviour in play, not function bytes) is complementary, but he may prefer one map. A wiki is a poor fit: upstream disabled it, no project of the four uses one (D2MOO's wiki aside, U).

### Not recommended

- GitHub Discussions: disabled upstream; on our fork they would be a place nobody visits. (V disabled.)
- A GitHub Projects board: disabled upstream; no sibling uses one; the same information is the issue checklist.
- One issue per deviation, filed in bulk: upstream's own `todo.md` and issue list are small and curated (14 open issues). A dump of dozens at once would drown them and breaks "one claim per issue" unless each is traced. File one per proof.
- Discord as the primary record: no durable trail, and we do not post there without the owner's go.

## 3. Recommendation

Ranked:

1. **A, then C: publish the fidelity docs in the public fork now, and route proven items through the existing PR path.** A is fully inside what the owner approved and gives anyone a link to read; C is what upstream asks for and what we already do. Together they do not need any new process from the maintainer.
2. **B (one tracking issue per act) after a first fork index exists and the owner agrees**, as a pointer that links each row to either the fork page or the proven PR. Low burden, matches his tracker, and the gap map can count it. Keep it to one issue per act and only rows with an address.
3. **D (a dashboard) last**, once A and B have a stable data shape (the chart JSON), as a second Pages site on the fork, only if there is outside demand.

Why this order: his stated priority is tracing, his accepted format is address-anchored claims, he already cites our Act 1 dashboard, and the unverified rows (a large part of the matrix) cannot honestly be filed as claims. A keeps those as leads in our space; B and C carry only what has an address.

### First concrete step (inside owner approval: docs in our repo and the public fork)

Create `docs/fidelity/` in the d2d-didle fork (and mirror the source in this repo under `docs/research/`), starting with Act 1 only:

1. `README.md`: what it is, what it is not ("leads and results from our own runs, game.exe 1.14d, not upstream's rows; each row cites an address or says it is unverified"), how to re-check, the legal line (no game data, no decompiled code), a link to the gap map and to upstream's `todo.md`.
2. `act1.md`: the Act 1 audit rewritten as one table per layer (see 4), and `act1-fidelity-chart.json` as published data with a short schema note.
3. A link line at the top of each file back to the evidence docs (`act1-monster-fidelity-2026-12-04.md`) with the tag legend V/S/U.
4. Owner review of the scrubbed text; nothing is pushed or posted until the owner says go (push to the fork is already pre-approved for `didle/line-ci*` fix branches only, so this needs its own go: U).

### Draft of the first public artifact (outline only, nothing posted)

Title: `Act 1 monster fidelity: where d2d differs from game.exe 1.14d, with addresses`

- Intro (3 lines): scope (Act 1 Normal, monsters and bosses), method (same save in both, emulator differentials, static reads), what the tags mean.
- Summary table: layer (placement, stats, skills, AI, cadence, drops, bosses) by status (differs, same, not checked), counts from the chart file's generator, dated.
- Per layer: a table, one row per behaviour: `behaviour`, `game.exe address` (a `FUN_` entry or table row), `d2d place` (file or function name, no code), `status` (differs, same, not checked), `evidence` (our command or probe, tagged V/S/U), `upstream state` (open issue or PR number, merged, none).
- "Already filed upstream" section: links to our merged PRs and open issues (#967, #953, #946 style), so a reader sees which rows are closed.
- "Leads, not claims": rows without a complete proof, labelled as such, each with what would prove it.
- "How to help": the three CONTRIBUTING.md kinds of work, pointing to the gap map; no new asks of the maintainer.
- Footer: the licence, the no-game-data statement, how it is generated, the date.

## 4. Questions for the owner (max 4)

1. **May we publish the fidelity docs in the public fork now, Act 1 first?** This means copying our Act 1 audit and chart into the fork under `docs/fidelity/`, scrubbed of names and private paths. It is not posted anywhere else and it asks nothing of upstream. A yes starts step one; a no leaves everything private.
2. **Do you want a tracking issue per act in upstream, eventually?** One issue per act with a checklist where every row has an address, linked to the fork pages. It uses his existing Issues tab and the `trace` label and costs him one read. It is something we post under your account, so it always needs your go, and we would only draft it until you say so.
3. **Should unproven rows ever leave our repo?** Rows with no complete proof are leads in upstream's vocabulary. We can keep them only in the fork pages, or also send them as `todo.md` rows (kind `check`) in a normal PR. The first is safer; the second feeds his gap map. Which do you prefer?
4. **How should we reach the Discord, if at all?** The maintainer answers there for questions. We could ask once whether a per-act issue or a fork page is welcome before posting either, or skip Discord and use only a GitHub issue. Your call, because it is a person-to-person ask under your name.
