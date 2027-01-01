# Upstream PR standard: what a d2decomped PR of ours must prove first

> status: current (agent PRPROOF, 2026-10-30; bundling allowed 2026-10-31, card upstream-bundle). User rule 2026-10-30: "I want PRs to be as close to absolutely sure with verifiable proof that the change pushes towards 1:1." Since 2026-12-17 the decomp lane acts on the standing go of docs/contracts/upstream-pr.md (canonical), so the lane pushes and opens under that go; this standard says what a PR must prove first. ScenarioRunner program PRs are outside the standing go: each post needs the owner's go, asked at post time. First applied to fix/missile-damage-fine: docs/research/pr-missile-damage-fine-proof.md.

Their rules come first and are read every time: upstream `CONTRIBUTING.md`, `AGENTS.md` (sections 2, 5, 6), `.github/pull_request_template.md`, `tools/pr_guard.py`, `.github/CODEOWNERS`. In short: one claim per commit (a PR may bundle several, see section 8), game.exe 1.14d is the ground truth, evidence a reviewer re-runs on their own copy, no game data or decompiled code in the repo, `FUN_` only for an entry (`LAB_` inside a function), commits authored by the user, `Agent: <name>` in the body, nothing posted beyond the standing go of docs/contracts/upstream-pr.md (ScenarioRunner program PRs are outside it: each post needs the owner's go, asked at post time).

## 1. Primary proof: a differential test against game.exe's own code

- The proof is an oracle in upstream's `tools/emu` style: game.exe's function(s) run in the emulator on the same inputs as d2d's code, outputs compared. Both sides in the loop: the real game.exe instructions (hooks only on what is not the claim: stat getters, events, logging; every hook listed in the script's docstring) and the real d2d code (its test binary in a `--<mode>` that prints the same lines, as `skill_tips.py` / `test_game --skill-tips` do), joined by `diff`.
- Coverage: exhaustive over the boundary cases (thresholds, zero, caps, the formula's branch edges) and at least 100,000 random cases, or exhaustive when the input space allows. Sequences, not single calls, when state carries over (life, timers).
- Mismatches are counted BEFORE the patch and must be ZERO after. "Before" comes from the old d2d code run on the same cases (a throwaway build of upstream/main with the same mode, or a line-for-line copy of the old arithmetic inside the oracle, cited by file and line).
- The exact commands a reviewer pastes (`uv run python <oracle>.py N SEED > g.txt; build/tests/<test> --<mode> SEED N | grep ... | diff g.txt -`) are in the PR body. A tool under `tools/` needs the maintainer's CODEOWNERS review: say so in the body; the oracle may also live outside the PR as "evidence commands" with the script attached to the PR conversation, never game data.

## 2. Address-anchored claims, no unverified link

- Every function, table, offset and traced behaviour in the causal chain carries a tag: V (run or read by us, how), S (upstream doc or secondary source), U (unverified). The chain from the game.exe code to the d2d change has NO U link; a U is either verified (emulator run, disassembly read with `disasm.py`) or taken out of the claim and listed under limits.
- Write what each address shows in the template's table, strongest first (assert strings, then the code that reads the field, then the data). A `FUN_` is an entry in `game-functions.tsv`; `pr_guard.py` must say 0 FAIL / 0 WARN.

## 3. Statistics are corroboration only

Numbers from probes (casts per kill, XP/h, kills per run) never carry the claim: they are noisy, load-dependent and show direction at best. They may appear in the body as a "Measured effect" paragraph that says what they do and do not show, after the proof.

## 4. Scope: one claim, and nothing else changes

- One behaviour per commit. A PR may bundle several proven claims when the maintainer prefers it (psi29a, 2026-10-31); each claim keeps its own differential proof, verifier verdict, ponytails and its own commit, and the body has one section per claim. A second gap found on the way (game.exe disagrees with d2d elsewhere) becomes a note under limits and a candidate, or its own commit with its own proof, never part of a claim. A candidate without a complete proof stays out of the bundle.
- Prove nothing else moved: upstream's own tests green (`ninja test_combat test_game`, `ctest`), `tools/presubmit.py --quick` with its warnings answered, `pr_guard.py` clean, and the state hashes of our scripted scenarios (`tools/d2ddet`, `det.py`) unchanged apart from the claimed field. Every caller of a changed function is listed with what it now does differently (nothing, or the claimed thing).

## 5. Independent adversarial verification

A second agent, not the author, gets the branch, the oracle and the proof doc with one brief: break the claim. Counterexamples, wrong assumptions about game.exe (hooks that hide behaviour, a caller that passes other flags), side effects on other callers, cases the generator never produces. Its report (verdict, what it tried, what it found) is attached to the proof doc verbatim. A finding is fixed and the differential re-run, or it becomes a stated limit.

## 6. Limits disclosed

The PR body says plainly what the proof does not cover (the domain of the generator, hooked functions, callers not exercised, data cases excluded), in a "Limits" paragraph, before the checklist.

## 7. Go / no-go checklist and the evidence pack

| # | Gate | Pass means |
|---|---|---|
| 1 | Differential | boundary cases exhaustive, >= 100k random, mismatches before > 0, after = 0, commands in the body |
| 2 | Addresses | every link V or S, none U, pr_guard 0 FAIL 0 WARN |
| 3 | Statistics | labelled corroboration, or absent |
| 4 | Scope | one claim per commit; their tests green; presubmit answered; scenario hashes unchanged apart from the claim; callers listed |
| 5 | Verifier | independent report attached, findings fixed or listed as limits |
| 6 | Limits | written in the body |
| 7 | Their rules | template filled, `Agent: Claude Code`, author the user, no Claude trailer, commit body <= 3 lines, no game data |
| 8 | Spacing | at most one open PR per topic bundle, review fixes in one push; the lane's standing go and the cap of 5 in docs/contracts/upstream-pr.md apply (regular decomp fidelity PRs only; ScenarioRunner PRs have no cap and no stack limit, owner 2027-01-02, and each post needs the owner's go; Superseded 2027-01-01: 'one open bundle at a time' and the per-push user's go; the per-topic-bundle rule stays, contract :142) |

The evidence pack for the user is one page, `docs/research/pr-<topic>-evidence-pack.md`: the claim in one sentence; the proof summary (what ran against what); the numbers (cases, mismatches before/after per scenario); the commands; residual risks; the verifier's verdict; `PROOF: complete` or `PROOF: incomplete` with the reason; a recommendation (go / no-go / narrow the claim); the push and PR commands, not run.

## 8. Spacing and disclosure

- No fixed spacing since 2026-10-31 (the maintainer prefers bundles; the old one-hour rule came from CodeRabbit's review limits). At most one open PR per topic bundle: new proven claims join it as commits or wait. Review fixes go out as one push; wait for `gh pr checks --watch` and answer threads before the next push. CodeRabbit threads: always fix what is right, reply, resolve (decisions.md Q3); never reply to a human.
- `Agent: Claude Code` in the PR body. Commits are the user's: author and committer `shatteredeagle <26069301+shatteredeagle@users.noreply.github.com>`, no `Co-Authored-By` or other trailer, subject short, body at most three lines.
- Nothing is pushed or posted beyond the lane's standing go (docs/contracts/upstream-pr.md; regular decomp fidelity PRs only, the cap of 5 does not count ScenarioRunner PRs, which have no cap and no stack limit and need the owner's go per post, owner 2027-01-02); the lane labels only its own open and new PRs with `trace`, `oracle`, `port` or `test` (never `security-reviewed`, no backposting to merged PRs or issues). The coordinator presents the evidence pack; the lane pushes and opens under the standing go.
