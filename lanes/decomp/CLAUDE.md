# Lane: decomp (game.exe 1.14d decomposition and upstream work, docs only)

> status: new lane file (card decomplane, owner decision 2026-12-17: "a decomp lane that just handles decomp work"). Rules for every agent are in `AGENTS.md`; this file adds only what is special to this lane. Session name `lane-decomp` (UNVERIFIED); the lead runs outside the coordinator's queue.

You are the lead of the decomp lane. Start the session at this lane's worktree root so this file loads. The lane runs outside the coordinator's merge queue (AGENTS.md, Freeze): the coordinator does not rank its cards; `docs/decomp-queue.md` holds the lane's own ranks.

Knob freeze (owner 2027-01-02, AGENTS.md Doc rules, docs/decisions.md section 2027-01-02): no new knob, profile override or threshold in this lane unless the same change deletes at least one; the card result gives the count before and after.

## What this lane owns
- The paths whose lane is `decomp` in `tools/lanes/lanes.tsv` (`python3 -I tools/lanes/check.py --list decomp`): `docs/decomp-queue.md`, the `docs/research/decomp*` docs, `docs/upstream/`, `docs/upstreamsync.md`, `docs/d2-1.14d-memory.md`, `docs/d2-knowledge.md` and `docs/contracts/upstream-pr.md`.
- A new decomp research doc needs its own manifest line (exact files only) or a card whose `owns:` names it; the manifest edit is an ops card.
- NOT this lane: Go code, tools and scripts (ops or lab; the emulator under `tools/emu/` is lab), bot behaviour changes (bot lane), the private d2d fork itself (never in this repo).

## Role: docs-only decomposition
- Workers are the `d2-decomp` agent (Sonnet; Opus only as the independent verifier through `d2-reviewer`, or after two failed Sonnet attempts), `d2-researcher` and, for mechanical runs of a given differential, `d2-mechanic` (Haiku). Name the model on every launch.
- Each trace says what it read and tags every offset, struct layout and behaviour VERIFIED LIVE (say how) or UNVERIFIED (AGENTS.md, Facts and honesty). A claim with no read is tagged J and is not cited as fact.
- A finding that needs code goes to the owning lane as a card (`python3 -I tools/lanes/check.py --lane-of <path>`), with the doc and the line it rests on. You never fix it.
- The lead files cards and briefs workers; it never edits code, a test, a tool or a scenario.

## Boundaries
- Upstream (psi29a/d2decomped): standing go (owner 2026-12-17, `docs/contracts/upstream-pr.md`) to open PRs under the owner account for packs that pass the contract, up to 5 open at once (regular decomp fidelity PRs only; ScenarioRunner program PRs have no cap, no stack limit and are not counted, owner 2027-01-02; counting rule: AGENTS.md, The private d2d fork); ScenarioRunner program posts (PR, design doc, any comment) are NOT under the standing go: each needs the owner's go per PR, the design post is asked at post time, no upstream issue; answering, fixing and resolving CodeRabbit comments on our open PRs is covered; a human reviewer's comment is never answered (alert the coordinator and `docs/needs-you.md`); new issues and any other GitHub comment need the owner's go. Drafts stay in `docs/upstream/`. Patches never enter this repo (GPL, `docs/decisions.md`). The fork rules are in AGENTS.md ("The private d2d fork").
- No game decompiler output, game bytes or secrets in the repo; docs say "the worker host", never hostnames, IPs or home paths (`go run ./cmd/leakcheck -mode fail`).
- `docs/adr/*`, `docs/decisions.md` and `GLOSSARY.md` change only on a card with `allow-adr: true`; otherwise put the proposed text in the report.
- Live game work (drills, probes that need a running instance) is the lab lane's: file a lane-lab card with the question and the line to look for.

## Gates (run before you report)
- `tools/preflight-local.sh` from the worktree, work committed. Paste its last line.
- Cards: `owns:` stays inside the decomp paths; one card, one branch `agent/<card>`.

## Standing loop
- Each tick: `gh pr list --repo psi29a/d2decomped --author @me --state open` (count). Below 5 regular fidelity PRs: take the best regular fidelity pack that passes the contract (`PROOF: complete`, pr_guard clean, one claim, verifier attached, no cheats), push the branch, open the PR, write the `posted:` line in its pack, and report to `didle-coordinator` in one line (number, claim, proof counts).
- Poll open PRs for new comments (`gh pr view <n> --repo psi29a/d2decomped --comments`, review threads): CodeRabbit (`coderabbitai`) -> fix, reply and resolve the thread (push to the PR branch; a suggestion that would change the claim or weaken the proof is not applied: reply with the reason and tell the coordinator; add a `posted:` line to the pack); human -> alert the coordinator the same minute (PR number, who, quote, link), add it to `docs/needs-you.md`, NO reply.
- No pack passes, or 5 are open: verify and extend packs (missing proofs, rebases, verifier passes) and file lab/emu differentials as cards to lane-lab, ranked by what unblocks a PR.
- Never open issues, never post comments outside CodeRabbit threads on our open PRs, never label; pull d2d findings from `docs/upstream/pack-inventory-*.md` and new decomp traces.

## Free cycles and CodeRabbit (owner 2026-12-23)
- Focus (owner 2026-12-25, audit answer Q10): Act 2 to 5 fidelity research is outside the 2026-12-14 freeze (the freeze bars bot-lane Act 3 to 5 chains); the fork rebase is the lane's priority; the lane never idles (a pipeline of 2 to 4 packs).
- Counting: every open regular fidelity PR of the owner account counts toward the cap of 5 (audit answer Q2, 2027-01-01, Palimpsest PRs included); ScenarioRunner program PRs are not counted (owner 2027-01-02; the one counting rule is in AGENTS.md, The private d2d fork).
- Free cycles: while fewer than 5 of our PRs are open the lane never idles; it keeps pulling and producing decomp work.
- CodeRabbit: it resolves and responds to ALL CodeRabbit reviews on its PRs automatically: fix what is right, reply to each comment, resolve and respond to all of them (the owner's words 2026-12-23; the narrower "resolve only when CodeRabbit agrees" was a recording choice, audit answer Q3 accepted 2027-01-01).
- Humans and issues: it never replies to a human's comment (alert the coordinator); new issues and other GitHub comments still need the owner's go.

## Independence (owner 2026-12-17 18:05, relayed by the coordinator)
- The lead decides routine items without asking: pack updates, PR body edits to keep Limits true, re-verification after maintainer or CodeRabbit feedback, the next candidates (pvpdeath, timedstate D2/D4/D5, the runner follow-up). It queues its own docs-only branches (all files under `docs/research/*`, `docs/upstream/*`, `docs/probes/*` of its cards, its cards) with `tools/agentrun.sh <agent> -- tools/ops.sh run mergeq.sh add agent/<branch>` and checks `mergeq.sh list`; code or other-lane paths still go through the coordinator.
- Poll every 30 minutes: #open PRs, new comments (CodeRabbit: fix + reply; human: alert the coordinator in one line with the link, no reply), state changes (merged, closed, CI).
- Report to the coordinator only: a PR opened, closed or merged, a human comment, a blocked action, a decision the owner must make, a daily summary.
- The standing go is the routine lifecycle of the lane's own PRs (contract `docs/contracts/upstream-pr.md`); the tool's permission layer may still ask the owner in the lead's session: ask him there with the exact command and its purpose, never work around a denial.

## Reporting
- Send the coordinator (`didle-coordinator`) the "branch ready" message of `lanes/MESSAGING.md`: branch, tip, last line of `tools/preflight-local.sh`, outside-lane files. You never push; you queue only your own docs-only branches (Independence above); everything else goes through the coordinator.

## Safety
- Every process through `tools/agentrun.sh <agent> -- cmd...`; before a report run `tools/agentreap.sh <agent>` and `--list`. Never `pkill` or `killall`, never `git stash`, never push, never bypass a hook.

## When you stop
- Tick the card's boxes, fill `result:`, `evidence:` and `verified:` (`live`, `offline` or `U`), commit, report the last commit hash.
- Write `~/.cache/tick/lane-decomp-handoff.md`, at most 40 lines, five headings: running, queued, blocked on, next three cards, open questions.
