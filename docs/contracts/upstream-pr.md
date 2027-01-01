---
id: upstream-pr
goal: G-E
status: in-force
enforced_by:
  - tools/d2ddet
  - cmd/d2ddet
---
# upstream-pr contract

## Purpose
What an upstream pull request to the decompilation project must prove and disclose before it is asked for: differential proof against game.exe, one claim per PR, evidence pack, authorship and body format, and no posting without the user's go.

> status: reconciled 2026-11-04 against docs/process/spec-ledger-20261104.md; pending deltas: none

## Requirements

### Requirement: Differential proof against game.exe
Every upstream PR claim SHALL carry a differential test that runs game.exe's own code and our code on the same inputs: boundary cases exhaustive plus at least 100000 random cases (or the whole input space when smaller), mismatches counted before the change and ZERO after, with the exact reproduce commands in the PR body. Source: docs/process/upstream-pr-standard.md section 1; user rule 2026-10-30.

> Exception (owner 2026-12-24/26): ladder PRs 1 to 3 carry the recorded exception evidence (two identical runs, five parallel processes identical, mutation cases); PR4 needed a real differential and was covered by the 2026-12-26 go. ScenarioRunner program PRs that are not claims against game.exe (cleanup, event-log, hash-coverage, JSON-file PRs) carry their own evidence per the program; the differential rule applies to PR4 and to fidelity claims (UNVERIFIED that this bites before the first such pack). Prose note only.

#### Scenario: Claim with proof
- **WHEN** a candidate PR is reviewed for go/no-go
- **THEN** the evidence pack lists the case counts, mismatches before (more than 0) and after (0), and commands a reviewer can paste

#### Scenario: Small input space
- **WHEN** the whole input space is under 100000 cases
- **THEN** it is run exhaustively and the pack shows 0 mismatches after the change

#### Scenario: Too few cases
- **WHEN** the random run covers fewer than 100000 cases and the input space is larger
- **THEN** the pack says `PROOF: incomplete` and the coordinator does not ask the user for a go

### Requirement: Address-anchored claims without unverified links
Each function, table, offset and traced behaviour in a claim's causal chain SHALL be tagged V (run or read by us, how), S (upstream doc) or U (unverified), and the chain from game.exe to our change MUST contain no U link: a U is verified or removed from the claim and listed under limits. Source: docs/process/upstream-pr-standard.md section 2.

#### Scenario: U link found
- **WHEN** one link of the chain is tagged U
- **THEN** it is verified by an emulator run or a disassembly read, or the claim is narrowed and the link listed under limits

### Requirement: pr_guard clean
Before a pack is marked complete the branch SHALL pass `tools/pr_guard.py` of the upstream project checkout (not in this repo) with 0 FAIL and 0 WARN. Source: docs/process/upstream-pr-standard.md section 2. Reconciled 2026-11-04 (source: ledger dead reference).

#### Scenario: Guard clean
- **WHEN** the branch is checked with pr_guard
- **THEN** it prints 0 FAIL and 0 WARN

### Requirement: Statistics are corroboration only
Probe statistics (casts per kill, XP per hour, kills per run) SHALL NOT carry a claim; they MAY appear after the proof in a labelled "Measured effect" paragraph that states what they do and do not show. Source: docs/process/upstream-pr-standard.md section 3.

#### Scenario: Statistics after a complete proof
- **WHEN** a pack includes probe statistics
- **THEN** they sit under a "Measured effect" paragraph after the proof

#### Scenario: Numbers without a proof
- **WHEN** a candidate has only statistical evidence
- **THEN** the pack is `PROOF: incomplete` and the recommendation is no-go or narrow the claim

### Requirement: One claim per PR
A change to the upstream project SHALL carry one claim per commit; a PR MAY bundle several claims when the maintainer prefers it, and each claim keeps its own differential proof, verifier verdict, ponytails and commit. A second gap found on the way is a limit note or its own commit, never folded into a claim. Source: docs/process/upstream-pr-standard.md section 4; maintainer (psi29a) 2026-10-31.

#### Scenario: Two proven claims
- **WHEN** two claims each have a complete proof and a verifier verdict
- **THEN** they MAY go in one PR as two commits, the body has one section per claim, and each section has its own numbers and limits

#### Scenario: Second gap found
- **WHEN** the work reveals another disagreement with game.exe
- **THEN** it is written under limits as a candidate, or becomes its own commit with its own proof, and no claim grows

#### Scenario: Claim without proof
- **WHEN** a candidate has no complete proof or verifier verdict
- **THEN** it stays out of the bundle and the pack lists why

### Requirement: Nothing else moved
Upstream's own tests, the `tools/presubmit.py --quick` warnings and the scripted state hashes (`tools/d2ddet`), both in the upstream project checkout (not in this repo), MUST be unchanged apart from the claimed field, and every caller of a changed function SHALL be listed with what it now does differently. Source: docs/process/upstream-pr-standard.md section 4. Reconciled 2026-11-04 (source: ledger dead reference).

#### Scenario: Hash drift
- **WHEN** a state hash differs in a field other than the claimed one
- **THEN** the pack is incomplete until the difference is explained or removed

#### Scenario: Callers listed
- **WHEN** a changed function has three callers
- **THEN** the pack lists all three with their changed or unchanged behaviour

### Requirement: Independent adversarial verification
Before the user is asked, a second agent that did not write the change SHALL try to break the claim and its report (verdict and at least one recorded attempt) is attached verbatim to the proof doc; each finding is fixed with the differential re-run or listed as a limit. Source: docs/process/upstream-pr-standard.md section 5.

#### Scenario: Verifier finds a counterexample
- **WHEN** the verifier reports a case where the claim fails
- **THEN** the change is fixed and the differential re-run, or the case is added to the limits

#### Scenario: No verifier report
- **WHEN** the evidence pack has no attached verifier report
- **THEN** the gate fails and no go is requested

### Requirement: Limits disclosed in the PR body
The PR body SHALL state what the proof does not cover (generator domain, hooked functions, unexercised callers, excluded data cases) in a "Limits" paragraph before the checklist. Source: docs/process/upstream-pr-standard.md section 6.

#### Scenario: Limits paragraph
- **WHEN** the PR body draft is checked
- **THEN** a "Limits" paragraph precedes the checklist

### Requirement: Evidence pack and go/no-go before asking
The coordinator SHALL give the user a one-page evidence pack (`docs/research/pr-<topic>-evidence-pack.md`: claim, proof summary, numbers, commands, residual risks, verifier verdict, `PROOF: complete` or `PROOF: incomplete`, recommendation, push and PR commands not run) and MUST NOT ask for a go while any of the eight checklist gates in docs/process/upstream-pr-standard.md section 7 fails. Source: user rule 2026-10-30.

#### Scenario: All gates pass
- **WHEN** gates 1 to 8 pass
- **THEN** the pack says `PROOF: complete` with a go recommendation and the unrun commands

#### Scenario: One gate fails
- **WHEN** any gate fails
- **THEN** the pack says `PROOF: incomplete` with the reason and recommends no-go or a narrower claim

### Requirement: PR authorship and body format
Upstream PR commits SHALL be authored and committed as the user (noreply identity) with no Co-Authored-By or other Claude trailer and a body of at most 3 lines, and the PR body MUST contain `Agent: Claude Code`. Source: upstream AGENTS.md section 5; docs/process/upstream-pr-standard.md section 8.

#### Scenario: Commit check
- **WHEN** the PR branch commits are listed before the pack goes to the user
- **THEN** author and committer are the user's noreply identity and no commit carries a trailer

#### Scenario: PR body
- **WHEN** the PR body draft is checked
- **THEN** it contains the line `Agent: Claude Code`

### Requirement: Standing go for contract-passing packs, otherwise nothing posted without the user's go
The decomp lane SHALL act on a STANDING GO (owner decision 2026-12-17, docs/decisions.md) to push a branch and open a PR on the upstream project, under the owner's account, for every evidence pack that passes this contract: `PROOF: complete`, differential proof complete, `tools/pr_guard.py` clean, one claim per PR, a verifier report attached, no test cheats. At most 5 of our PRs are open at once, counted with `gh pr list --repo psi29a/d2decomped --author @me --state open`; at 5 the lane stops opening PRs and instead verifies and extends packs and answers review findings, and it resumes opening when the count drops below 5 (merge, close or reply); with free cycles and fewer than 5 open it keeps pulling and producing decomp work and never idles. The lane reports each opened PR to the coordinator in one line (number, claim, proof counts). On the lane's own open PRs the lane SHALL respond to and fix ALL CodeRabbit comments (login `coderabbitai`): it pushes the fixes to the PR branch, replies on the thread and resolves it. The lane MUST NEVER respond to a human reviewer's comment (maintainer, contributor, anyone not CodeRabbit): it alerts the coordinator the same minute with a one-line message (PR number, who, quote, link) and adds the item to `docs/needs-you.md`. A fix SHALL keep this contract (one claim per PR, proof counts intact); a CodeRabbit suggestion that would change the claim or weaken the proof is NOT applied: the lane replies with the reason and tells the coordinator. The standing go covers the routine lifecycle of the lane's OWN open PRs on the upstream project: open, edit the title and description (`gh pr edit`), push fixes to the PR branches on the owner's fork, fix and reply to CodeRabbit comments, and keep the packs and their `posted:` lines current. LABELS (owner go 2026-12-27): on our own open PRs and the PRs the lane opens from now on, the lane SHALL set the maintainer's labels that match the PR: `trace` (a claim checked against game.exe), `oracle` (a `tools/emu` oracle run against d2d), `port` (d2d's code changed to match game.exe, with its test), `test` (a test fixed or added on its own). The lane MUST NOT set `security-reviewed` (a maintainer's label), MUST NOT label or comment on merged or closed PRs or on issues (no backposting), and MUST NOT create labels. It does NOT cover: replying to a human reviewer, closing, merging or reopening a PR, new issues, comments anywhere else, labels beyond the scheme above, anything on another repository, or a pack that does not pass. Those MUST have the owner's go on their own. (Scope as relayed by the coordinator from the owner's words of 2026-12-17 18:05, "the decomp lane needs to be more independent, we shouldn't have to babysit every PR"; the coordinator adds the decisions.md line. The permission layer of the tool still asks the owner for each action it does not already allow; ask there, do not work around it.) Source: user decisions 2026-12-23 (cap 5, owner via the coordinator), 2026-12-17 and 2026-12-10 (amends AGENTS.md upstream rules and the earlier per-PR go); `upstream-pr:<topic>` exclusive resource.

> Counting rule (owner 2027-01-01, audit answer Q2): every open PR of the owner account counts, as the maintainer sees it (`--author @me`, as above); this supersedes the 2026-12-22 line that only decomp-lane PRs count. Ladder PRs (audit answer Q13): the 2026-12-23 sub-cap "at most two ladder PRs open at once" is replaced by the cap of 5; a ladder exception (2026-12-24, PR4 go 2026-12-26 per decisions.md; an earlier text here said 2026-12-27) lets PR4 go out under it (docs/decisions.md section 2027-01-01 and the 2026-12-27 lines), and PR5 (the --scenario app tier) stayed in our fork at that time (superseded by the 2027-01-02 note below: the whole-session tier is offered upstream). OPEN point: the maintainer's question on #1245 is unanswered (owner's call).

> Amended 2027-01-02 (owner): ScenarioRunner program PRs have NO cap and no stack limit and are not counted; the cap of 5 is for regular decomp fidelity PRs of the owner account (Palimpsest PRs included, audit answer Q2). The "PR5 stays in our fork" sentence is superseded by the scenario runner program (decisions.md 2027-01-02): the whole-session (session) tier is offered upstream, design post first, and the design post is asked of the owner at post time. The count command counts ScenarioRunner PRs too, so the coordinator names how they are excluded (label or title prefix). Prose note only.

> Scope 2027-01-02 (owner): the standing go covers packs that pass this contract. It does not cover ScenarioRunner program posts (design post, offer of the whole-session tier, cleanup PRs, event-log and hash-coverage PRs, the JSON scenario file, deaths_started, the PR4 differential): each needs the owner's go per post (PR, design doc or any comment). Prose note only.

#### Scenario: Pack passes the contract and fewer than 5 PRs are open
- **WHEN** a pack says `PROOF: complete`, pr_guard is clean, the verifier report is attached and the open count is below 5
- **THEN** the lane pushes and opens the PR without asking, adds the `posted:` line to the pack, and reports it to the coordinator in one line

#### Scenario: Five PRs open
- **WHEN** the open count of regular decomp fidelity PRs is 5 (not for ScenarioRunner program PRs)
- **THEN** the lane opens nothing; it verifies and extends packs and handles review findings until a PR merges, closes or is answered

#### Scenario: Pack does not pass
- **WHEN** a pack says `PROOF: incomplete` or lacks a verifier report
- **THEN** it stops and reports; the commands stay unrun in the pack

### Requirement: PR spacing and bundled follow-ups
Our upstream work SHALL have at most one open PR per topic bundle unless the maintainer says otherwise; review fixes SHALL go out as one push after `gh pr checks` is green. The fixed one-hour spacing no longer applies. Source: docs/process/upstream-pr-standard.md section 8; maintainer 2026-10-31.

#### Scenario: Second PR too soon
- **WHEN** a bundle for a topic is still open
- **THEN** new proven claims for that topic join it as commits or wait; no second PR is opened

#### Scenario: Review fixes
- **WHEN** a PR needs three small fixes after review
- **THEN** they go out as one push under the standing go (requirement above)

### Requirement: No game data in an upstream PR
An upstream PR SHALL contain no decompiled Blizzard code and no game data; oracle scripts are attached as evidence commands and a reviewer supplies their own game copy. The repo-wide rule is owned by capability public-split. Source: upstream CONTRIBUTING and AGENTS; `pr_guard` evidences it.

#### Scenario: Oracle needs game files
- **WHEN** a reviewer reproduces the proof
- **THEN** they supply their own game copy and the PR contains none of its data

### Requirement: Every upstream post is logged
Every push or post to the upstream project (branch push, PR open, comment, reply) SHALL be recorded as a dated line `posted: <date> <what> <url or sha> <user go ref>` in that topic's evidence pack (`docs/research/pr-<topic>-evidence-pack.md`); a post made by the coordinator alone needs the log line, not a change card. Source: user go 2026-10-31 (spec-sme review); backfilled in the packs of PRs 134, 135 and 136.

#### Scenario: Review reply posted
- **WHEN** the coordinator replies to a review comment on an open PR
- **THEN** the topic's evidence pack gains a `posted:` line with the date, what was posted, its URL and the user's go reference

#### Scenario: Post without a line
- **WHEN** an upstream push or comment exists but its pack has no `posted:` line
- **THEN** the pack is incomplete and the line is added before the next post
